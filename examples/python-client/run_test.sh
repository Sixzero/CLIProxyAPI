#!/bin/bash
set -e

echo "🚀 CLIProxyAPI + Claude Testing Script"
echo "======================================"
echo

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check if binary exists
if [ ! -f "../../cli-proxy-api" ]; then
    echo -e "${RED}❌ cli-proxy-api binary not found!${NC}"
    echo "Run: cd ../.. && go build -o cli-proxy-api ./cmd/server"
    exit 1
fi

# Check if authenticated
if [ ! -d "$HOME/.cli-proxy-api" ] || [ -z "$(ls -A $HOME/.cli-proxy-api/anthropic_*.json 2>/dev/null)" ]; then
    echo -e "${YELLOW}⚠️  No Claude authentication found${NC}"
    echo
    echo "Please authenticate first:"
    echo "  cd ../.."
    echo "  ./cli-proxy-api anthropic-login"
    echo
    echo "This will open your browser to log in to Claude Code."
    exit 1
fi

echo -e "${GREEN}✅ Authentication found${NC}"
ls -1 $HOME/.cli-proxy-api/anthropic_*.json | head -1
echo

# Setup Python virtual environment
if [ ! -d "venv" ]; then
    echo -e "${BLUE}📦 Creating Python virtual environment...${NC}"
    python3 -m venv venv
    source venv/bin/activate
    pip install -q --upgrade pip
    pip install -q -r requirements.txt
    echo -e "${GREEN}✅ Virtual environment ready${NC}"
    echo
else
    source venv/bin/activate
fi

# Check if server is already running
if lsof -Pi :8317 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${GREEN}✅ CLIProxyAPI server already running on port 8317${NC}"
    echo
else
    echo -e "${YELLOW}⚠️  CLIProxyAPI server not running${NC}"
    echo
    echo "Please start the server in another terminal:"
    echo "  cd ../.."
    echo "  ./cli-proxy-api run --config examples/python-client/test_config.yaml"
    echo
    echo "Or run in background:"
    echo "  ./cli-proxy-api run --config examples/python-client/test_config.yaml > /tmp/cliproxy.log 2>&1 &"
    echo
    exit 1
fi

# Run the examples
echo -e "${BLUE}🧪 Running Claude example...${NC}"
echo "================================================"
python simple_claude_example.py
echo
echo

echo -e "${BLUE}🧪 Running OpenAI-compatible example...${NC}"
echo "================================================"
python openai_compatible_example.py

echo
echo -e "${GREEN}✅ All tests completed!${NC}"
