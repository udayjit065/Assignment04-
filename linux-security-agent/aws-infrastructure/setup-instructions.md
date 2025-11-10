# AWS Setup Instructions - Manual Steps

## Prerequisites
- AWS Account with appropriate permissions
- AWS CLI configured (optional, for easier setup)
- Basic understanding of AWS services

---

## Step 1: Create DynamoDB Table

1. Go to **DynamoDB** in AWS Console
2. Click **Create table**
3. Configure:
   - **Table name**: `linux-security-reports`
   - **Partition key**: `hostname` (String)
   - **Sort key**: `timestamp` (String)
   - **Table settings**: Use default settings
   - **Capacity mode**: On-demand
4. Click **Create table**

### Enable TTL (Time To Live)
1. Go to **Additional settings** tab
2. Enable **Time to live**
3. TTL attribute: `ttl` (Number)
4. This will auto-delete old records

---

## Step 2: Create Lambda Function

1. Go to **Lambda** in AWS Console
2. Click **Create function**
3. Choose **Author from scratch**
4. Configure:
   - **Function name**: `linux-security-receiver`
   - **Runtime**: Python 3.11
   - **Architecture**: x86_64
5. Click **Create function**

### Add Code
1. Copy the code from `lambda-function.py`
2. Paste into the Lambda code editor
3. Click **Deploy**

### Configure Environment Variables
1. Go to **Configuration** → **Environment variables**
2. Add:
   - `DYNAMODB_TABLE_NAME` = `linux-security-reports`
   - `API_KEY` = (your secret API key - optional, for additional validation)

### Set Permissions
1. Go to **Configuration** → **Permissions**
2. Click on the **Execution role**
3. Add inline policy:
   ```json
   {
     "Version": "2012-10-17",
     "Statement": [
       {
         "Effect": "Allow",
         "Action": [
           "dynamodb:PutItem",
           "dynamodb:GetItem",
           "dynamodb:Query"
         ],
         "Resource": "arn:aws:dynamodb:*:*:table/linux-security-reports"
       }
     ]
   }
   ```

### Increase Timeout
1. Go to **Configuration** → **General configuration**
2. Edit timeout: **30 seconds**
3. Memory: **256 MB**

---

## Step 3: Create API Gateway

1. Go to **API Gateway** in AWS Console
2. Click **Create API**
3. Choose **REST API** → **Build**
4. Configure:
   - **Protocol**: REST
   - **Create new API**: New API
   - **API name**: `linux-security-api`
   - **Endpoint Type**: Regional
5. Click **Create API**

### Create Resource
1. Click **Actions** → **Create Resource**
2. **Resource Name**: `reports`
3. **Resource Path**: `reports`
4. Click **Create Resource**

### Create Method
1. Select `/reports` resource
2. Click **Actions** → **Create Method** → **POST**
3. Configure:
   - **Integration type**: Lambda Function
   - **Use Lambda Proxy integration**: ✅ Checked
   - **Lambda Function**: `linux-security-receiver`
   - **Lambda Region**: (your region)
4. Click **Save** → **OK** (when prompted to give API Gateway permission)

### Enable API Key
1. Click on the **POST** method
2. Click **Method Request**
3. **API Key Required**: `true`
4. Click the checkmark to save

### Deploy API
1. Click **Actions** → **Deploy API**
2. **Deployment stage**: `[New Stage]`
3. **Stage name**: `prod`
4. **Stage description**: `Production`
5. Click **Deploy**

**Copy the Invoke URL** - you'll need this! It looks like:
```
https://abc123xyz.execute-api.us-east-1.amazonaws.com/prod/reports
```

---

## Step 4: Create API Key

1. In API Gateway, go to **API Keys** (left sidebar)
2. Click **Create API Key**
3. Configure:
   - **Name**: `linux-security-api-key`
   - **Description**: `API Key for Linux Security Agent`
   - **API key**: (auto-generated or enter custom)
4. Click **Save**

**Copy the API Key value** - you'll need this!

### Create Usage Plan
1. Go to **Usage Plans** (left sidebar)
2. Click **Create**
3. Configure:
   - **Name**: `linux-security-usage-plan`
   - **Throttle**: 
     - Burst: `100`
     - Rate: `50` requests/second
   - **Quota**: 
     - Limit: `10000` requests/day
4. Click **Next**
5. **Add API stage**:
   - Select your API: `linux-security-api`
   - Stage: `prod`
6. Click **Next**
7. **Add API key**:
   - Select: `linux-security-api-key`
8. Click **Done**

---

## Step 5: Test the Setup

### Test with curl

```bash
curl -X POST https://YOUR_API_ENDPOINT/prod/reports \
  -H "Content-Type: application/json" \
  -H "X-API-Key: YOUR_API_KEY" \
  -d '{
    "timestamp": "2024-01-15T10:30:00Z",
    "hostname": "test-server",
    "system": {
      "hostname": "test-server",
      "os_release": "Ubuntu 22.04",
      "kernel_version": "5.15.0",
      "distribution_id": "ubuntu",
      "cpu_count": 4,
      "memory_mb": 8192
    },
    "packages": [
      {
        "name": "curl",
        "version": "7.81.0",
        "status": "installed"
      }
    ],
    "cis_checks": [
      {
        "id": "1.1",
        "title": "Test check",
        "status": "pass",
        "severity": "high",
        "evidence": "Test evidence"
      }
    ]
  }'
```

Expected response:
```json
{
  "status": "success",
  "message": "Report received for test-server",
  "packages_count": 1,
  "cis_checks_count": 1,
  "failed_checks_count": 0
}
```

### Verify in DynamoDB
1. Go to **DynamoDB** → **Tables** → `linux-security-reports`
2. Click **Explore table items**
3. You should see the test record

---

## Step 6: Configure the Agent

Now update your Linux Security Agent with the endpoint and API key:

```bash
./agent \
  --endpoint https://YOUR_API_ENDPOINT/prod/reports \
  --key YOUR_API_KEY \
  --interval 300
```

---

## Step 7: Monitor and Troubleshoot

### CloudWatch Logs
1. Go to **CloudWatch** → **Log groups**
2. Find `/aws/lambda/linux-security-receiver`
3. View logs for errors or issues

### API Gateway Metrics
1. Go to **API Gateway** → Your API → **Metrics**
2. Monitor:
   - Count (requests)
   - 4XX Errors
   - 5XX Errors
   - Latency

### DynamoDB Metrics
1. Go to **DynamoDB** → **Tables** → `linux-security-reports` → **Metrics**
2. Monitor:
   - Consumed read capacity
   - Consumed write capacity
   - Throttled requests

---

## Cost Estimation

For ~100 servers sending data every 5 minutes:
- **API Gateway**: ~28,800 requests/day = ~$0.50/month
- **Lambda**: ~28,800 invocations/day = ~$0.10/month (assuming 256MB, 1s execution)
- **DynamoDB**: On-demand pricing = ~$0.25 per million writes = ~$0.20/month
- **Data Transfer**: Minimal (small payloads)

**Total estimated cost**: ~$1-2/month for 100 servers

---

## Security Best Practices

1. **Rotate API Keys**: Change API keys periodically
2. **Use AWS Secrets Manager**: Store API keys in Secrets Manager instead of hardcoding
3. **Enable CloudTrail**: Log all API Gateway and Lambda invocations
4. **Set up Alarms**: CloudWatch alarms for failed requests or high error rates
5. **VPC Configuration**: If needed, configure Lambda in VPC for additional security
6. **Encryption**: Enable encryption at rest for DynamoDB

---

## Troubleshooting

### 403 Forbidden
- Check API key is correct
- Verify API key is associated with usage plan
- Check API Gateway method has API key required enabled

### 500 Internal Server Error
- Check CloudWatch logs for Lambda errors
- Verify DynamoDB table name matches environment variable
- Check IAM permissions for Lambda role

### Timeout Errors
- Increase Lambda timeout (currently 30 seconds)
- Check DynamoDB throttling metrics
- Verify network connectivity

---

## Next Steps

1. Set up CloudWatch alarms for monitoring
2. Create DynamoDB Global Secondary Indexes for querying by date
3. Set up automated reports or dashboards
4. Configure data retention policies
5. Set up alerting for failed security checks

