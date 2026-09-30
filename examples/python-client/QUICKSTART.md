# Quick Start Guide: Test CLIProxyAPI with Claude

This guide will get you up and running with CLIProxyAPI in under 5 minutes.

## Step 1: Build/Download CLIProxyAPI

### Option A: Download Pre-built Binary (Easiest)
```bash
# Check releases page for your platform
# https://github.com/router-for-me/CLIProxyAPI/releases
```

### Option B: Build from Source
```bash
cd /home/six/repo/awesome/CLIProxyAPI
go build -o cli-proxy-api ./cmd/server
```

## Step 2: Create Basic Config

Create a minimal `config.yaml`:

```bash
cat > config.yaml << 'EOF'
# Server port
port: 8317

# Authentication directory
auth-dir: "~/.cli-proxy-api"

# API keys (any string works for local testing)
api-keys:
  - "test-key-12345"

# Enable debug logging to see what's happening
debug: true
EOF
```

## Step 3: Start the Server

```bash
./cli-proxy-api run
```

You should see:
```
INFO Server starting on port 8317
```

Keep this terminal open!

## Step 4: Authenticate with Claude Code (New Terminal)

Open a new terminal and run:

```bash
./cli-proxy-api anthropic-login
```

This will:
1. Open your browser
2. Ask you to log in to Claude Code
3. Save credentials to `~/.cli-proxy-api/`

**Verify authentication:**
```bash
ls ~/.cli-proxy-api/
# Should show: anthropic_*.json
```

## Step 5: Install Python Dependencies

```bash
cd examples/python-client
python3 -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
pip install -r requirements.txt
```

## Step 6: Run the Example!

```bash
python simple_claude_example.py
```

Expected output:
```
🚀 CLIProxyAPI + Claude Code Example

📝 Sending message to Claude via proxy...

✅ Response from Claude:

CLIProxyAPI is a proxy server that lets you use your existing AI subscription
credentials (like Claude Code or ChatGPT) to access AI models through standard
API interfaces, eliminating the need for separate API keys.

📊 Usage: Usage(input_tokens=23, output_tokens=45)
```

## Step 7: Try the OpenAI-Compatible Example

```bash
python openai_compatible_example.py
```

This demonstrates using the OpenAI SDK to talk to Claude through the proxy!

## Troubleshooting

### Server won't start
```bash
# Check if port is already in use
lsof -i :8317

# Kill existing process if needed
kill -9 <PID>
```

### "Connection refused" error
- Make sure the server is running in another terminal
- Check `http://localhost:8317/health` in your browser

### "No authentication found"
```bash
# Re-run authentication
./cli-proxy-api anthropic-login

# Check credentials exist
ls -la ~/.cli-proxy-api/
cat ~/.cli-proxy-api/anthropic_*.json  # Should show JSON with tokens
```

### Import errors in Python
```bash
# Make sure virtual environment is activated
source venv/bin/activate

# Reinstall dependencies
pip install -r requirements.txt
```

## What's Next?

1. **Try other providers**: Run `./cli-proxy-api openai-login` for ChatGPT
2. **Load balancing**: Authenticate multiple accounts for automatic failover
3. **Use with AI tools**: Configure Cline, Factory Droids, or other tools to use `http://localhost:8317`
4. **Advanced config**: Check `config.example.yaml` for all options

## Architecture Diagram

```
┌─────────────────┐
│  Python Script  │
│  (OpenAI SDK)   │
└────────┬────────┘
         │ HTTP: localhost:8317
         ▼
┌─────────────────┐
│  CLIProxyAPI    │
│  (Translator)   │
└────────┬────────┘
         │ Uses OAuth tokens from ~/.cli-proxy-api/
         ▼
┌─────────────────┐
│   Claude API    │
│  (Anthropic)    │
└─────────────────┘
```

The beauty: Your script thinks it's talking to a standard API, but it's actually using your personal Claude Code subscription!
