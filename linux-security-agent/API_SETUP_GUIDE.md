# API Setup Guide for Linux Security Agent

## What is the API?

The agent sends security reports to an **HTTP API endpoint** (typically AWS API Gateway). The API receives JSON data containing:
- System information
- Installed packages
- CIS security check results

---

## Option 1: Test Without API (Dry Run Mode)

**Easiest way to test the agent without setting up an API:**

```bash
./agent --dry-run
```

This will print all collected data to the console without sending it anywhere. Perfect for testing!

---

## Option 2: Set Up AWS API Gateway

### Step 1: Create API Gateway in AWS

1. Go to AWS Console → API Gateway
2. Create a new REST API
3. Create a POST method (e.g., `/reports`)
4. Set up API Key authentication
5. Deploy the API to get your endpoint URL

**Example endpoint URL:**
```
https://abc123xyz.execute-api.us-east-1.amazonaws.com/prod/reports
```

### Step 2: Create an API Key

1. In API Gateway, go to "API Keys"
2. Create a new API Key
3. Copy the API key value
4. Associate it with your API

### Step 3: Configure the Agent

```bash
./agent \
  --endpoint https://your-api-gateway-url.amazonaws.com/prod/reports \
  --key YOUR_API_KEY_HERE \
  --interval 300
```

---

## Option 3: Create a Simple Test Server (For Development)

You can create a simple HTTP server to receive the data for testing:

### Python Test Server Example

Create `test_server.py`:

```python
from http.server import HTTPServer, BaseHTTPRequestHandler
import json

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        content_length = int(self.headers['Content-Length'])
        post_data = self.rfile.read(content_length)
        
        # Get API key from header
        api_key = self.headers.get('X-API-Key', '')
        print(f"API Key: {api_key}")
        
        # Parse JSON
        try:
            data = json.loads(post_data.decode('utf-8'))
            print("\n=== Received Report ===")
            print(f"Hostname: {data.get('hostname')}")
            print(f"Timestamp: {data.get('timestamp')}")
            print(f"Packages: {len(data.get('packages', []))}")
            print(f"CIS Checks: {len(data.get('cis_checks', []))}")
            print("\nFull JSON:")
            print(json.dumps(data, indent=2))
        except Exception as e:
            print(f"Error parsing JSON: {e}")
        
        # Send success response
        self.send_response(200)
        self.send_header('Content-type', 'application/json')
        self.end_headers()
        self.wfile.write(b'{"status": "received"}')

if __name__ == '__main__':
    server = HTTPServer(('localhost', 8080), Handler)
    print("Test server running on http://localhost:8080")
    print("Press Ctrl+C to stop")
    server.serve_forever()
```

**Run the test server:**
```bash
python3 test_server.py
```

**Run the agent pointing to your test server:**
```bash
./agent \
  --endpoint http://localhost:8080 \
  --key test-key-123 \
  --interval 60
```

---

## What Data Does the API Receive?

The agent sends a JSON payload with this structure:

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "hostname": "server-01",
  "system": {
    "hostname": "server-01",
    "os_release": "Ubuntu 22.04.3 LTS",
    "kernel_version": "5.15.0-91-generic",
    "distribution_id": "ubuntu",
    "cpu_count": 4,
    "memory_mb": 8192,
    "uptime": "5 days"
  },
  "packages": [
    {
      "name": "curl",
      "version": "7.81.0-1ubuntu1.10",
      "status": "installed"
    }
  ],
  "cis_checks": [
    {
      "id": "1.1",
      "title": "Ensure password complexity requirements are configured",
      "status": "pass",
      "severity": "high",
      "evidence": "Password complexity requirements are properly configured"
    }
  ]
}
```

---

## HTTP Request Details

The agent sends:
- **Method**: POST
- **Content-Type**: `application/json`
- **Header**: `X-API-Key: YOUR_API_KEY`
- **Header**: `User-Agent: linux-security-agent/1.0`
- **Body**: JSON report (as shown above)

The API should respond with:
- **Status Code**: 200-299 (success)
- Any other status code will be treated as an error

---

## Configuration Options

### Command Line Arguments

```bash
./agent [options]

Options:
  --endpoint string    AWS API Gateway endpoint URL (required unless --dry-run)
  --key string         API key for authentication (required unless --dry-run)
  --interval int       Collection interval in seconds (default: 300 = 5 minutes)
  --dry-run            Print data without sending to AWS
```

### Examples

**Test mode (no API needed):**
```bash
./agent --dry-run
```

**Production with custom interval:**
```bash
./agent \
  --endpoint https://api.example.com/reports \
  --key my-secret-key \
  --interval 600
```

**Quick test (1 minute interval):**
```bash
./agent \
  --endpoint http://localhost:8080 \
  --key test-key \
  --interval 60
```

---

## Troubleshooting

### Error: "API endpoint required"
- **Solution**: Either provide `--endpoint` or use `--dry-run` flag

### Error: "HTTP request failed"
- Check if the endpoint URL is correct
- Verify the API is running and accessible
- Check network connectivity

### Error: "HTTP 401" or "HTTP 403"
- Verify your API key is correct
- Check if API key authentication is properly configured on the server

### Error: "HTTP 404"
- Check the endpoint URL path is correct
- Verify the API route exists

---

## Quick Start Summary

1. **For Testing**: Use `--dry-run` (no API needed)
2. **For Development**: Use the Python test server above
3. **For Production**: Set up AWS API Gateway and provide endpoint + key

