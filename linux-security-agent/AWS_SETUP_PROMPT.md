# AI Assistant Prompt: AWS Integration Setup for Linux Security Agent

**Copy and paste this entire prompt to your AI assistant (ChatGPT, Claude, etc.) to get help setting up AWS integration.**

---

## Context

I have a Go-based Linux Security Agent that collects system security information and needs to send it to AWS. The agent collects:
- System information (hostname, OS, kernel, CPU, memory)
- Installed packages list
- CIS security benchmark check results

## Current Code Structure

The agent has a sender module (`internal/sender/aws_client.go`) that sends HTTP POST requests with:
- **Method**: POST
- **Content-Type**: `application/json`
- **Header**: `X-API-Key: {apiKey}` (for authentication)
- **Header**: `User-Agent: linux-security-agent/1.0`
- **Body**: JSON report containing timestamp, hostname, system info, packages array, and cis_checks array

The main agent (`cmd/agent/main.go`) accepts command-line flags:
- `--endpoint`: AWS API Gateway endpoint URL (required)
- `--key`: API key for authentication (required)
- `--interval`: Collection interval in seconds (default: 300)
- `--dry-run`: Test mode (prints data locally without sending)

## JSON Payload Structure

The agent sends this JSON structure:

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "hostname": "server-hostname",
  "system": {
    "hostname": "server-hostname",
    "os_release": "Ubuntu 22.04.3 LTS",
    "kernel_version": "5.15.0-91-generic",
    "distribution_id": "ubuntu",
    "cpu_count": 4,
    "memory_mb": 8192,
    "uptime": "5 days"
  },
  "packages": [
    {
      "name": "package-name",
      "version": "1.0.0",
      "status": "installed"
    }
  ],
  "cis_checks": [
    {
      "id": "1.1",
      "title": "Check description",
      "status": "pass",
      "severity": "high",
      "evidence": "Check result details"
    }
  ]
}
```

## What I Need Help With

Please help me set up a complete AWS infrastructure to receive and store this data. I need:

1. **AWS API Gateway Setup**
   - REST API endpoint that accepts POST requests
   - API Key authentication (validates the `X-API-Key` header)
   - Proper CORS configuration if needed
   - Integration with AWS Lambda or other backend service

2. **Backend Processing Service**
   - AWS Lambda function (or similar) to receive and process the data
   - Validate the API key
   - Parse and store the JSON payload

3. **Data Storage**
   - Store the reports in AWS DynamoDB (or suggest better alternatives)
   - Table structure optimized for querying by hostname, timestamp, and check results
   - Consider partitioning strategy for scalability

4. **Infrastructure as Code**
   - CloudFormation template or Terraform configuration
   - Or step-by-step AWS Console instructions if preferred

5. **Security Best Practices**
   - Secure API key management (AWS Secrets Manager or Parameter Store)
   - IAM roles and policies
   - Encryption at rest and in transit

6. **Testing & Validation**
   - How to test the endpoint before deploying the agent
   - Sample curl commands to verify the setup
   - Error handling and logging

## Specific Requirements

- The agent sends data every 5 minutes (configurable) from potentially hundreds of Linux servers
- Need to handle concurrent requests from multiple agents
- Should be cost-effective for a production environment
- Need to be able to query historical data by hostname and date range
- Should alert or log failed security checks (status: "fail")

## Preferred AWS Services

- API Gateway (REST API)
- Lambda (for processing)
- DynamoDB (for storage)
- CloudWatch (for logging/monitoring)
- IAM (for security)

## Deliverables I Need

1. Complete step-by-step setup instructions OR Infrastructure as Code (CloudFormation/Terraform)
2. Lambda function code (Python or Node.js preferred, but Go is fine too)
3. DynamoDB table schema design
4. IAM policies and roles configuration
5. API Gateway configuration details
6. Testing instructions and sample curl commands
7. Cost estimation for handling ~100 servers sending data every 5 minutes

## Additional Context

- I have AWS CLI configured and access to AWS Console
- I'm comfortable with AWS services but need guidance on the architecture
- The agent code is already written and working in dry-run mode
- I need production-ready solution with proper error handling and monitoring

Please provide a complete, working solution that I can deploy and test.

