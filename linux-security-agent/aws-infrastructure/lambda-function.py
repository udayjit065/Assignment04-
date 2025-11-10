"""
AWS Lambda function to receive and process Linux Security Agent reports
"""
import json
import boto3
import os
from datetime import datetime
from decimal import Decimal

# Initialize DynamoDB client
dynamodb = boto3.resource('dynamodb')
table_name = os.environ.get('DYNAMODB_TABLE_NAME', 'linux-security-reports')
table = dynamodb.Table(table_name)

# Initialize CloudWatch Logs
logs = boto3.client('logs')
log_group = os.environ.get('LOG_GROUP_NAME', '/aws/lambda/linux-security-receiver')


def decimal_default(obj):
    """Convert Decimal to float for JSON serialization"""
    if isinstance(obj, Decimal):
        return float(obj)
    raise TypeError


def lambda_handler(event, context):
    """
    Process incoming security reports from Linux Security Agent
    
    Expected event structure:
    {
        "timestamp": "2024-01-15T10:30:00Z",
        "hostname": "server-01",
        "system": {...},
        "packages": [...],
        "cis_checks": [...]
    }
    """
    
    try:
        # Parse the request body
        if 'body' in event:
            # API Gateway proxy integration
            body = json.loads(event['body']) if isinstance(event['body'], str) else event['body']
        else:
            # Direct invocation
            body = event
        
        # Extract data
        timestamp = body.get('timestamp', datetime.utcnow().isoformat() + 'Z')
        hostname = body.get('hostname', 'unknown')
        system_info = body.get('system', {})
        packages = body.get('packages', [])
        cis_checks = body.get('cis_checks', [])
        
        # Validate API key (if needed - check against environment variable or Secrets Manager)
        api_key = event.get('headers', {}).get('X-API-Key') or event.get('headers', {}).get('x-api-key')
        expected_key = os.environ.get('API_KEY')
        
        if expected_key and api_key != expected_key:
            return {
                'statusCode': 401,
                'body': json.dumps({'error': 'Invalid API key'})
            }
        
        # Count failed security checks
        failed_checks = [check for check in cis_checks if check.get('status') == 'fail']
        failed_count = len(failed_checks)
        
        # Prepare DynamoDB item
        # Using hostname + timestamp as composite key for uniqueness
        item = {
            'hostname': hostname,
            'timestamp': timestamp,
            'system_info': json.loads(json.dumps(system_info, default=decimal_default)),
            'packages_count': len(packages),
            'packages': json.loads(json.dumps(packages[:100], default=decimal_default)),  # Limit to first 100
            'cis_checks_count': len(cis_checks),
            'cis_checks': json.loads(json.dumps(cis_checks, default=decimal_default)),
            'failed_checks_count': failed_count,
            'failed_checks': json.loads(json.dumps(failed_checks, default=decimal_default)),
            'ttl': int(datetime.utcnow().timestamp()) + (90 * 24 * 60 * 60)  # 90 days TTL
        }
        
        # Store in DynamoDB
        table.put_item(Item=item)
        
        # Log failed checks to CloudWatch
        if failed_checks:
            log_message = {
                'hostname': hostname,
                'timestamp': timestamp,
                'failed_checks': failed_checks,
                'severity': 'warning'
            }
            print(json.dumps(log_message))
        
        # Return success response
        return {
            'statusCode': 200,
            'headers': {
                'Content-Type': 'application/json',
                'Access-Control-Allow-Origin': '*'  # Adjust for production
            },
            'body': json.dumps({
                'status': 'success',
                'message': f'Report received for {hostname}',
                'packages_count': len(packages),
                'cis_checks_count': len(cis_checks),
                'failed_checks_count': failed_count
            })
        }
        
    except json.JSONDecodeError as e:
        return {
            'statusCode': 400,
            'body': json.dumps({'error': f'Invalid JSON: {str(e)}'})
        }
    except Exception as e:
        print(f"Error processing report: {str(e)}")
        return {
            'statusCode': 500,
            'body': json.dumps({'error': f'Internal server error: {str(e)}'})
        }

