# AWS Cost Watch (ACW)

**ACW** is a command-line tool for monitoring AWS costs and analyzing the usage of AWS services like S3 and EC2. Easily track your cloud spending and gain insights into resource utilization directly from your terminal.

## Features

- View AWS cost summaries
- Analyze usage of AWS services (S3, EC2, etc.)
- Simple CLI interface
- Group costs by service
- Monthly cost granularity

## Usage

### General Usage

```sh
acw [command] [options]
```

### Available Commands

*   `cost`: Retrieves and displays AWS cost and usage information.

#### Cost Command

The `cost` command fetches and displays your AWS costs, grouped by service.

```sh
acw cost
```
This command retrieves cost data for the past month, grouped by AWS service, and prints it to the console. It uses the AWS credentials configured in your environment (e.g., via environment variables or the AWS CLI configuration).

## Configuration

ACW relies on the standard AWS configuration methods. Ensure you have your AWS credentials configured correctly, typically via:

*   Environment variables (`AWS_REGION`)
*   AWS CLI configuration (`aws configure`)
*   IAM role (if running on EC2 or other AWS services)

The AWS region can be specified using the `AWS_REGION` environment variable. If not specified, ACW will use the default region configured in your AWS CLI configuration.

## License

Creative Commons Attribution-NonCommercial 4.0 International License