package app

import (
	"context"
	"errors"
	"vpnpanel/internal/audit"
	"vpnpanel/internal/broker"
	"vpnpanel/internal/config"
	"vpnpanel/internal/db"
	"vpnpanel/internal/handlers"
	"vpnpanel/internal/jobsvc"
	projectlogger "vpnpanel/internal/logger"
	"vpnpanel/internal/repository"
	"vpnpanel/internal/service"
	"vpnpanel/internal/storage"
	"vpnpanel/internal/telegrambot"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"github.com/wagslane/go-rabbitmq"
	"gorm.io/gorm"
)

type Server struct {
	Router *gin.Engine

	StorageRepo    *repository.StorageRepo
	ServersService *repository.ServerRepo
	VPNService     *service.VPNService
	MobileService  *service.MobileService

	TelegramController   *handlers.TelegramController
	ComplaintsController *handlers.ComplaintsController
	UserController       *handlers.UserController
	ServersController    *handlers.ServersController
	PanelController      *handlers.PanelController
	VpnController        *handlers.VpnController
	MediaController      *handlers.MediaController
	NodesController      *handlers.NodesController
	MobileController     *handlers.MobileController
	SystemController     *handlers.SystemController

	telegramBot      *telegrambot.Bot
	telegramNotifier *telegrambot.Notifier

	ResultConsumer      *rabbitmq.Consumer
	AgentEventsConsumer *rabbitmq.Consumer
	Cron                *cron.Cron

	Config config.Config
}

func NewServer(cfg config.Config, environmentConfig ...config.Config) (*Server, error) {
	envCfg := cfg
	if len(environmentConfig) > 0 {
		envCfg = environmentConfig[0]
	}
	serverService := repository.NewServerRepo(db.DB)

	minioClient, err := storage.NewMinioClient(
		cfg.MinIO.Endpoint,
		cfg.MinIO.AccessKey,
		cfg.MinIO.SecretKey,
		cfg.MinIO.Bucket,
		cfg.MinIO.UseSSL,
	)
	if err != nil {
		projectlogger.Fatal(err)
	}

	teleRepo := repository.NewTelegramRepo(db.DB)
	complaintRepo := repository.NewComplaintRepo(db.DB)
	userRepo := repository.NewUserRepo(db.DB)
	serversRepo := repository.NewServerRepo(db.DB)
	vpnRepo := repository.NewVpnRepo(db.DB)
	storageRepo := repository.NewStorageRepo(minioClient)
	nodeRepo := repository.NewNodeRepo(db.DB)
	logger := projectlogger.Default()
	auditLogger := audit.NewLogger(repository.NewAuditRepo(db.DB))
	usersService := service.NewUsersService(teleRepo, auditLogger)
	var vpnPublisher service.VPNCommandPublisher
	var snapshotPublisher service.SnapshotCommandPublisher
	if broker.GlobalProducer != nil {
		vpnPublisher = broker.GlobalProducer
		snapshotPublisher = broker.GlobalProducer
	}
	// Kept only for applying results from commands published by pre-migration
	// versions. New provisioning never writes job_batches or jobs.
	legacyJobService := jobsvc.NewService(
		repository.NewJobsRepo(db.DB),
		serversRepo,
		auditLogger,
		broker.GlobalProducer,
	)
	vpnService := service.NewVPNService(vpnRepo, teleRepo, vpnPublisher)
	mobileService := service.NewMobileService(repository.NewMobileRepo(db.DB), vpnRepo, vpnService, cfg.Mobile)
	supportService := service.NewSupportService(teleRepo, complaintRepo, storageRepo)
	nodeService := service.NewNodeService(nodeRepo, snapshotPublisher)

	logger.Info("telegram bot init started", "component", "startup", "operation", "telegram_bot_init", "telegram_enabled", cfg.Telegram.Enabled, "telegram_proxy_enabled", cfg.Telegram.ProxyURL != "")
	tgBot, err := telegrambot.New(cfg.Telegram, telegrambot.Deps{
		Users:   usersService,
		VPN:     vpnService,
		Support: supportService,
		Mobile:  mobileService,
		Logger:  logger,
	})
	if err != nil {
		logger.Error("telegram bot init failed", err, "component", "startup", "operation", "telegram_bot_init", "telegram_enabled", cfg.Telegram.Enabled, "telegram_proxy_enabled", cfg.Telegram.ProxyURL != "")
		return nil, err
	}
	var tgNotifier *telegrambot.Notifier
	if tgBot != nil {
		tgNotifier = tgBot.Notifier()
		tgBot.Start()
		logger.Info("telegram bot lifecycle started", "component", "startup", "operation", "telegram_bot_start", "telegram_enabled", cfg.Telegram.Enabled)
	} else {
		logger.Info("telegram bot skipped", "component", "startup", "operation", "telegram_bot_init", "telegram_enabled", cfg.Telegram.Enabled, "reason", "disabled")
	}

	s := &Server{
		ServersService: serverService,
		VPNService:     vpnService,
		MobileService:  mobileService,
		StorageRepo:    storageRepo,

		TelegramController:   handlers.NewTelegramController(storageRepo, teleRepo, usersService, vpnService),
		ComplaintsController: handlers.NewComplaintsController(complaintRepo),
		UserController:       handlers.NewUserController(userRepo, vpnService, auditLogger),
		ServersController:    handlers.NewServersController(serversRepo, nodeService),
		PanelController:      handlers.NewPanelController(),
		VpnController:        handlers.NewVpnController(vpnRepo, vpnService),
		MediaController:      handlers.NewMediaController(storageRepo),
		NodesController:      handlers.NewNodesController(nodeService),
		MobileController:     handlers.NewMobileController(mobileService),
		SystemController:     handlers.NewSystemController(envCfg, cfg, repository.NewSettingsRepo(db.DB), auditLogger),

		telegramBot:      tgBot,
		telegramNotifier: tgNotifier,

		Cron:   cron.New(cron.WithSeconds()),
		Config: cfg,
	}

	if broker.GlobalProducer != nil {
		rabbitConsumersReady := true
		logger.Info("rabbit consumers starting", "component", "startup", "operation", "rabbit_consumers_start", "events_queue", cfg.RabbitMQ.EventsQueue, "result_queue", cfg.RabbitMQ.ResultQueue)
		agentEventsConsumer, err := broker.GlobalProducer.StartAgentEventConsumer(
			cfg.RabbitMQ.EventsExchange,
			cfg.RabbitMQ.EventsQueue,
			cfg.RabbitMQ.EventsRouting,
			func(event broker.NodeSnapshotEvent) (bool, error) {
				_, stale, err := nodeService.ApplySnapshot(context.Background(), event)
				return stale, err
			},
			nil,
		)
		if err != nil {
			rabbitConsumersReady = false
			broker.MarkUnavailable(err)
			logger.Error("failed to start RabbitMQ agent events consumer", err, "component", "startup", "operation", "rabbit_consumers_start", "exchange", cfg.RabbitMQ.EventsExchange, "queue", cfg.RabbitMQ.EventsQueue, "routing_key", cfg.RabbitMQ.EventsRouting)
		} else {
			s.AgentEventsConsumer = agentEventsConsumer
			logger.Info("rabbit agent events consumer started", "component", "startup", "operation", "rabbit_consumers_start", "exchange", cfg.RabbitMQ.EventsExchange, "queue", cfg.RabbitMQ.EventsQueue, "routing_key", cfg.RabbitMQ.EventsRouting)
		}

		consumer, err := broker.GlobalProducer.StartResultConsumer(
			cfg.RabbitMQ.ResultQueue,
			func(event broker.JobResultEvent) error {
				var notification *service.VPNReadyNotification
				var err error
				if event.ProfileID != 0 && event.BatchID == 0 {
					// New provisioning flow: vpn_profile_nodes is the command ledger
					// and domain state. No jobs/job_batches lookup is required.
					notification, err = vpnService.ApplyCommandResult(context.Background(), event)
				} else {
					// Temporary compatibility for commands published by older panel
					// versions before the profile-node migration.
					_, job, legacyErr := legacyJobService.ApplyResult(event)
					if legacyErr != nil {
						if errors.Is(legacyErr, gorm.ErrRecordNotFound) {
							logger.Warn("legacy job result ignored", "job_id", event.JobID, "batch_id", event.BatchID, "reason", "job_not_found")
							return nil
						}
						logger.Error("legacy job result apply failed", legacyErr, "job_id", event.JobID, "batch_id", event.BatchID)
						return legacyErr
					}
					notification, err = vpnService.ApplyAgentCreateResult(job, event)
				}
				if err != nil {
					logger.Error("vpn agent result apply failed", err, "job_id", event.JobID, "batch_id", event.BatchID)
					return err
				}

				if notification != nil {
					logger.Info("agent vpn result applied", "tg_id", notification.TgID, "protocol", notification.Protocol, "job_id", event.JobID, "batch_id", event.BatchID)
					logger.Info("vpn link saved", "tg_id", notification.TgID, "protocol", notification.Protocol, "job_id", event.JobID, "batch_id", event.BatchID)
					if tgNotifier != nil {
						if err := tgNotifier.SendVPNReady(notification.TgID, notification.Link); err != nil {
							logger.Error("telegram vpn ready notification failed", err, "tg_id", notification.TgID, "protocol", notification.Protocol)
						}
					}
				}

				return nil
			},
			func(event broker.NodeSnapshotEvent) (bool, error) {
				_, stale, err := nodeService.ApplySnapshot(context.Background(), event)
				return stale, err
			},
		)
		if err != nil {
			rabbitConsumersReady = false
			broker.MarkUnavailable(err)
			logger.Error("failed to start RabbitMQ result consumer", err, "component", "startup", "operation", "rabbit_consumers_start", "queue", cfg.RabbitMQ.ResultQueue)
		} else {
			s.ResultConsumer = consumer
			logger.Info("rabbit result consumer started", "component", "startup", "operation", "rabbit_consumers_start", "queue", cfg.RabbitMQ.ResultQueue)
		}
		if rabbitConsumersReady {
			broker.MarkReady()
		}
	} else {
		logger.Warn("rabbit consumers skipped", "component", "startup", "operation", "rabbit_consumers_start", "reason", "producer_not_configured")
	}

	s.Router = s.Routes()
	return s, nil
}

func (s *Server) CronStart() {
	if s.ServersService == nil {
		projectlogger.Println("ServersService is nil; cron jobs skipped")
		return
	}

	projectlogger.Println("legacy online polling cron disabled; node monitoring uses agent snapshot events")
	s.Cron.AddFunc("@daily", func() {
		s.ServersService.ClearStats()
	})
	if s.VPNService != nil && s.VPNService.CanPublishCommands() {
		s.Cron.AddFunc("@every 30s", func() {
			published, err := s.VPNService.ReconcilePending(context.Background(), 100)
			if err != nil {
				projectlogger.Error("vpn provisioning reconcile failed", err, "component", "vpn_reconciler", "operation", "reconcile")
				return
			}
			if published > 0 {
				projectlogger.Info("vpn provisioning reconciled", "component", "vpn_reconciler", "operation", "reconcile", "published_count", published)
			}
		})
	}
	if s.MobileService != nil {
		s.Cron.AddFunc("@hourly", func() {
			if err := s.MobileService.Cleanup(); err != nil {
				projectlogger.Error("mobile cleanup failed", err, "component", "mobile_cleanup")
			}
		})
	}

	s.Cron.Start()
}

func (s *Server) Close() {
	if s.telegramBot != nil {
		s.telegramBot.Stop()
	}
	if s.ResultConsumer != nil {
		s.ResultConsumer.Close()
	}
	if s.AgentEventsConsumer != nil {
		s.AgentEventsConsumer.Close()
	}
	if s.Cron != nil {
		s.Cron.Stop()
	}
}
