# Python Client Example for CLIProxyAPI

This example demonstrates how to use your Claude Code subscription with CLIProxyAPI through a standard Python client.

## Setup

### 1. Start CLIProxyAPI Server

```bash
# In the CLIProxyAPI directory
./cli-proxy-api run
```

The server will start on `http://localhost:8317` by default.

### 2. Authenticate with Claude Code

```bash
# Run the authentication flow
./cli-proxy-api anthropic-login
```

This will:
- Open your browser for OAuth login
- Store credentials in `~/.cli-proxy-api/`
- Enable the proxy to use your Claude subscription

### 3. Install Python Dependencies

```bash
cd examples/python-client
pip install -r requirements.txt
```

### 4. Run the Example

```bash
python simple_claude_example.py
```

## What's Happening?

1. **Client Configuration**: The Anthropic Python SDK is configured to point to your local proxy instead of the official API:
   ```python
   client = Anthropic(
       api_key="proxy-api-key",  # Any non-empty string
       base_url="http://localhost:8317"  # Your local proxy
   )
   ```

2. **API Key**: The proxy doesn't validate the API key - it uses your OAuth credentials from `~/.cli-proxy-api/` instead.

3. **Request Flow**:
   ```
   Python Client → CLIProxyAPI (localhost:8317) → Claude Code OAuth → Claude API
   ```

4. **Response**: The proxy translates Claude's response format to match the official Anthropic SDK expectations.

## Available Models

With Claude Code subscription, you can typically use:
- `claude-sonnet-4.5`
- `claude-opus-4.5`
- `claude-3-5-sonnet-20241022`
- `claude-3-5-haiku-20241022`

Check your Claude Code subscription for available models.

## Troubleshooting

### "Connection refused"
- Make sure CLIProxyAPI is running: `./cli-proxy-api run`
- Check if port 8317 is available: `lsof -i :8317`

### "No authentication found"
- Run authentication: `./cli-proxy-api anthropic-login`
- Check credentials exist: `ls ~/.cli-proxy-api/`

### "Model not available"
- Verify your Claude subscription includes the requested model
- Check the proxy logs for more details

## Other Providers

The same pattern works for other providers:

### OpenAI Codex
```bash
# Authenticate
./cli-proxy-api openai-login

# Use with OpenAI Python SDK
from openai import OpenAI
client = OpenAI(api_key="proxy-key", base_url="http://localhost:8317/v1")
```

### Gemini
```bash
# Authenticate
./cli-proxy-api gemini-login

# Use with OpenAI Python SDK (OpenAI-compatible)
from openai import OpenAI
client = OpenAI(api_key="proxy-key", base_url="http://localhost:8317/v1")
```

## Next Steps

- Check out the [main documentation](https://help.router-for.me/)
- Explore load balancing with multiple accounts
- Configure custom model mappings in `config.yaml`
- Try integrating with AI coding tools like Cline or Factory Droids
