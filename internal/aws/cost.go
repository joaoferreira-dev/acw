package aws

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
)

func initCostExplorerClient() *costexplorer.Client {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(os.Getenv("AWS_REGION")),
		config.WithRetryMaxAttempts(5),
	)
	if err != nil {
		log.Fatalf("Failed to load SDK configuration, %v", err)
	}

	costExplorerClient := costexplorer.NewFromConfig(cfg)

	return costExplorerClient
}

func getTimePeriod() *types.DateInterval {
	endDate := time.Now().Format("2006-01-02")
	startDate := time.Now().AddDate(0, -1, 0).Format("2006-01-02")

	timePeriod := &types.DateInterval{
		Start: aws.String(startDate),
		End:   aws.String(endDate),
	}

	return timePeriod
}

func InitCostExplorerProcess() {
	input := &costexplorer.GetCostAndUsageInput{
		TimePeriod:  getTimePeriod(),
		Granularity: types.GranularityMonthly, // Or types.GranularityDaily
		Metrics:     []string{"BlendedCost"},  // Or "UnblendedCost", "UsageQuantity"
		GroupBy: []types.GroupDefinition{
			{
				Type: types.GroupDefinitionTypeDimension,
				Key:  aws.String("SERVICE"),
			},
		},
	}

	svc := initCostExplorerClient()

	res, err := svc.GetCostAndUsage(context.TODO(), input)
	if err != nil {
		log.Fatalf("Failed to get cost and usage, %v", err)
	}

	for _, result := range res.ResultsByTime {
		log.Printf("Time Period: %s - %s\n", *result.TimePeriod.Start, *result.TimePeriod.End)
		for _, group := range result.Groups {
			log.Printf("  Service: %s, Cost: %s\n", group.Keys[0], *group.Metrics["BlendedCost"].Amount)
		}
	}
}
