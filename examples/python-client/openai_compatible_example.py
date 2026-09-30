#!/usr/bin/env python3
"""
Alternative example using OpenAI SDK with Claude via CLIProxyAPI.
This shows how any OpenAI-compatible client can use Claude through the proxy.
"""

from openai import OpenAI

# Point to your local CLIProxyAPI server
PROXY_BASE_URL = "http://localhost:8317/v1"
API_KEY = "proxy-api-key"


def main():
    print("🔄 Using OpenAI SDK with Claude via CLIProxyAPI\n")

    # Initialize OpenAI client pointing to proxy
    client = OpenAI(
        api_key=API_KEY,
        base_url=PROXY_BASE_URL,
    )

    print("📝 Sending message to Claude using OpenAI SDK format...\n")

    # Use OpenAI SDK format, but it goes to Claude!
    response = client.chat.completions.create(
        model="claude-sonnet-4.5",
        messages=[
            {
                "role": "user",
                "content": "What's 2+2? Answer in one sentence."
            }
        ],
        temperature=0.7,
        max_tokens=100,
    )

    print("✅ Response from Claude:\n")
    print(response.choices[0].message.content)
    print(f"\n📊 Usage: {response.usage}")
    print(f"🤖 Model: {response.model}")


def test_multiple_messages():
    """Example with conversation history"""
    print("\n\n💬 Testing conversation with history...\n")

    client = OpenAI(
        api_key=API_KEY,
        base_url=PROXY_BASE_URL,
    )

    response = client.chat.completions.create(
        model="claude-sonnet-4.5",
        messages=[
            {"role": "user", "content": "My name is Alice."},
            {"role": "assistant", "content": "Nice to meet you, Alice!"},
            {"role": "user", "content": "What's my name?"}
        ],
        max_tokens=50,
    )

    print("Response:", response.choices[0].message.content)


if __name__ == "__main__":
    try:
        main()
        test_multiple_messages()
    except Exception as e:
        print(f"\n❌ Error: {e}")
        print("\nMake sure:")
        print("1. CLIProxyAPI is running: ./cli-proxy-api run")
        print("2. Claude is authenticated: ./cli-proxy-api anthropic-login")
