#!/usr/bin/env python3
"""
Simple example demonstrating CLIProxyAPI usage with Claude subscription.

Prerequisites:
1. CLIProxyAPI server running (default port 8317)
2. Claude Code OAuth authenticated (run: cli-proxy-api anthropic-login)
3. Python packages: pip install anthropic
"""

import os
from anthropic import Anthropic

# Point to your local CLIProxyAPI server
PROXY_BASE_URL = "http://localhost:8317"

# Use any non-empty string as API key (required by SDK but not validated by proxy)
# The proxy uses your OAuth credentials from ~/.cli-proxy-api/ instead
API_KEY = "proxy-api-key"


def main():
    print("🚀 CLIProxyAPI + Claude Code Example\n")

    # Initialize Anthropic client pointing to proxy
    client = Anthropic(
        api_key=API_KEY,
        base_url=PROXY_BASE_URL,
    )

    print("📝 Sending message to Claude via proxy...\n")

    # Make a simple API call
    message = client.messages.create(
        model="claude-sonnet-4.5",  # or "claude-opus-4.5"
        max_tokens=1024,
        messages=[
            {
                "role": "user",
                "content": "Explain what CLIProxyAPI does in one sentence."
            }
        ]
    )

    print("✅ Response from Claude:\n")
    print(message.content[0].text)
    print(f"\n📊 Usage: {message.usage}")


def test_streaming():
    """Example with streaming response"""
    print("\n\n🔄 Testing streaming response...\n")

    client = Anthropic(
        api_key=API_KEY,
        base_url=PROXY_BASE_URL,
    )

    print("Response: ", end="", flush=True)

    with client.messages.stream(
        model="claude-sonnet-4.5",
        max_tokens=1024,
        messages=[
            {
                "role": "user",
                "content": "Count from 1 to 5 slowly."
            }
        ]
    ) as stream:
        for text in stream.text_stream:
            print(text, end="", flush=True)

    print("\n")


if __name__ == "__main__":
    try:
        main()
        test_streaming()
    except Exception as e:
        print(f"\n❌ Error: {e}")
        print("\nTroubleshooting:")
        print("1. Is CLIProxyAPI running? (check http://localhost:8317)")
        print("2. Did you authenticate? Run: cli-proxy-api anthropic-login")
        print("3. Check authentication files in ~/.cli-proxy-api/")
