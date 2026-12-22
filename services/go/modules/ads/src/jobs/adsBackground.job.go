package jobs

import (
	"context"
	"log/slog"
	"time"

	"nantty/modules/ads/src/container"
	"nantty/modules/ads/src/modules/reporting/delivery"
	advanceexperiments "nantty/modules/ads/src/modules/tools/commands/advanceExperiments"
	evaluaterules "nantty/modules/ads/src/modules/tools/commands/evaluateRules"
	"nantty/modules/ads/src/services"
	"nantty/platform/servicemodule"
)

func RunBackgroundJobsUntilContextDone(ctx context.Context, deployed *container.Container) {
	settlement := services.AdSettlement{Client: deployed.Client, Now: deployed.Now}
	source := services.CreatorStandingSource{Database: deployed.Database, Schema: deployed.Settings.CreatorsSchema}
	members := services.CreatorProgramMembers{Client: deployed.Client, Now: deployed.Now}
	go runEvery(ctx, 5*time.Minute, deployed, "creator standing reconciliation", func(ctx context.Context) error {
		return source.Reconcile(ctx, members, deployed.Now().UTC())
	})
	go runEvery(ctx, deployed.Settings.CandidateRefresh, deployed, "candidate refresh", func(ctx context.Context) error { return deployed.Candidates.ReloadFromDatabase(ctx) })
	go runEvery(ctx, deployed.Settings.SettlementInterval, deployed, "spend settlement", func(ctx context.Context) error {
		_, err := settlement.SettlePendingCharges(ctx)
		return err
	})
	runAdFundsJobsUntilContextDone(ctx, deployed)
	go runEvery(ctx, deployed.Settings.SettlementInterval, deployed, "lifecycle sweep", func(ctx context.Context) error { return AdvanceFinishedItemsToCompleted(ctx, deployed) })
	go runEvery(ctx, time.Minute, deployed, "automated rules", func(ctx context.Context) error {
		_, err := (evaluaterules.Handler{Container: deployed}).Execute(ctx)
		return err
	})
	go runEvery(ctx, time.Minute, deployed, "experiments", func(ctx context.Context) error { return (advanceexperiments.Handler{Container: deployed}).Execute(ctx) })
	go runEvery(ctx, deployed.Settings.ReportSweepInterval, deployed, "scheduled reports", func(ctx context.Context) error { return delivery.EnqueueDueReports(ctx, deployed) })
	if deployed.QueueConsumer != nil {
		go servicemodule.SuperviseWorkerUntilContextDone(ctx, deployed.Logger, "ads scheduled report consumer", func(ctx context.Context) error {
			return deployed.QueueConsumer.ConsumeQueueUntilContextDone(ctx, deployed.Settings.ReportQueueName, delivery.HandleQueueMessage(deployed), deployed.Logger)
		})
		go servicemodule.SuperviseWorkerUntilContextDone(ctx, deployed.Logger, "ads domain event consumer", func(ctx context.Context) error {
			return deployed.QueueConsumer.ConsumeQueueUntilContextDone(ctx, deployed.Settings.DomainEventsQueueName, HandleDomainEventMessage(deployed), deployed.Logger)
		})
	}
	go runEvery(ctx, deployed.Settings.RetentionInterval, deployed, "raw impression retention", func(ctx context.Context) error {
		_, err := PruneSettledRawImpressions(ctx, deployed)
		return err
	})
	<-ctx.Done()
}

func runEvery(ctx context.Context, interval time.Duration, deployed *container.Container, name string, work func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := work(ctx); err != nil && ctx.Err() == nil {
			deployed.Logger.Warn("ads background job failed", slog.String("job", name), slog.Any("error", err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
