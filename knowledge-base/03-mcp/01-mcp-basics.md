# 🔌 Model Context Protocol (MCP) – An Agnostic Knowledge Base for LLMs
Status: Active
Version: 1.0.0
Last updated: 2026-01-21
Owner: Dariusz, Andrii, Marek

Model Context Protocol (MCP) is an **open standard** that bridges AI models (LLMs) with external data sources, tools, and services. Think of MCP as a *universal adapter* (like "USB-C for AI") that standardizes how AI assistants invoke functions or retrieve information from various systems. MCP eliminates the need for custom integrations, enabling AI agents to seamlessly access live knowledge, files, databases, or APIs beyond their trained knowledge. This empowers more dynamic and context-aware AI behavior – for example, a coding assistant can query your documentation or a chatbot can fetch data from a database – all through the same protocol.

## 📋 Table of Contents

* [🚀 Introduction](#🚀-introduction)
* [⚙️ How MCP Works](#⚙️-how-mcp-works)
* [🛠️ Using MCP in Development](#🛠️-using-mcp-in-development)
* [⚠️ Limitations](#⚠️-limitations)
* [💡 Examples](#💡-examples)
* [📚 Further Resources](#📚-further-resources)

## 🚀 Introduction

Modern AI assistants struggle to incorporate **real-time context** outside their training data. Historically, connecting LLMs to external data required brittle custom code for each use case. In late 2024, Anthropic introduced **Model Context Protocol (MCP)** to solve this problem with a **universal framework** for connecting AI models to external tools and knowledge sources.

MCP is **model-agnostic** and open. Any AI model (OpenAI GPT-4, Anthropic Claude, or local LLMs) can use MCP's interface. By February 2025, over **1,000** community-built MCP connectors were available. Major tools including Replit, Sourcegraph, GitHub Copilot, and Cursor have implemented MCP support.

## ⚙️ How MCP Works

MCP defines a **client–server architecture** using JSON-RPC 2.0 messages. An AI application runs an **MCP client**, and each external integration runs as an **MCP server**. The server exposes:

* 🔧 **Tools**: Functions the AI can call (e.g., "search documents", "run SQL query")
* 📄 **Resources**: Data that can be retrieved (e.g., files, notes, knowledge base entries)
* 💬 **Prompts**: Predefined prompt templates or workflows

### Basic Flow

```mermaid
sequenceDiagram
    participant U as User
    participant A as AI Assistant
    participant S as MCP Server
    U->>A: Ask question needing external data
    A->>S: List available tools
    S-->>A: Returns tool definitions
    A->>S: Call specific tool with parameters
    S-->>A: Returns tool result
    A->>U: Responds with integrated result
```

**Key Steps:**

1. **Discovery**: Client connects and discovers available tools
2. **Decision**: LLM decides which tool to use based on user request
3. **Execution**: MCP client calls the tool via JSON-RPC
4. **Integration**: Result is fed back into the AI's response

## 🛠️ Using MCP in Development

### 🖥️ IDE Integration

Tools like **Cursor IDE** and **GitHub Copilot Chat** support MCP plugins. You can enable tools for GitHub Issues, database queries, etc. When you ask questions needing those tools, the AI uses MCP automatically.

### 📚 Knowledge Bases

MCP makes it easy to expose project-specific data:

* **SourceSage**: Ingests codebases for AI querying
* **Markdown Sidecar**: Exposes documentation from packages
* **Custom servers**: For internal docs and style guides

### 🤖 Automation

MCP enables AI to take actions:

* Run test cases or spin up dev servers
* Git operations (commit history, pull requests)
* Cloud resource management
* Multi-step DevOps tasks

### 🚀 How to use MCP

1. **Use existing clients**: Claude Desktop, GitHub Copilot Chat, or Cursor
2. **Docker approach**: Use Docker's MCP Catalog (100+ pre-built servers)
3. **Custom development**: Use official MCP SDKs (Python, TypeScript)

## ⚠️ Limitations

### 🧠 Tool Overload

* **Problem**: Too many tools (>128) can hit API limits or confuse the model

* **Solution**: Enable only relevant tools for the task at hand

### 🔧 Server Management

* **Problem**: Each MCP server is another process to maintain

* **Solution**: Use Docker containers and focus on local development initially

### 🔒 Security

* **Problem**: AI can access sensitive data or take dangerous actions

* **Solution**: Implement user consent, least privilege access, and explicit tool approval

### 🔑 Authentication

* **Problem**: Early versions lacked built-in auth

* **Solution**: Recent updates include OAuth 2.0 support for cloud deployments

## 💡 Examples

### ✅ Good Practice: Simple Custom Tool

```python
# Python: Simple MCP server
from mcp.server.fastmcp import FastMCP

mcp = FastMCP("demo")

@mcp.tool()
def greet(name: str) -> str:
    """Return a greeting message for the given name."""
    return f"Hello, {name}!"

if __name__ == "__main__":
    mcp.run()
```

**Why good**: Simple, well-defined, follows MCP standards.

### ❌ Bad Practice: Tool Overload

```python
# Bad: Loading 200+ tools at once
available_tools = load_all_mcp_tools()  # Too many!
ai_assistant.set_available_tools(available_tools)
# Result: Errors or poor performance
```

**Why bad**: Overwhelming the model reduces effectiveness.

**Better**: Enable 5-10 relevant tools - you can use additional code to dynamically load tools based on context.

## 📚 Further Resources

* 📖 **Official MCP Documentation**: [ModelContextProtocol.io](https://modelcontextprotocol.io/) - Specification and tutorials
* 🔧 **Stytch Blog**: Comprehensive developer introduction with OAuth examples [Stytch Blog](https://stytch.com/blog/oauth-for-mcp-explained-with-a-real-world-example)
* 📘 **OpenCV Guide**: Beginner-friendly MCP introduction [OpenCV MCP Servers](https://github.com/GongRzhe/opencv-mcp-server)
* 👥 **Community**: [r/mcp subreddit](https://www.reddit.com/r/mcp) and [Docker MCP Catalog](https://hub.docker.com/search?q=mcp&type=image)

## 📖 Key Takeaways

* 🔌 **MCP standardizes AI-tool connections** across different platforms
* 🚀 **Easy integration** with existing development tools
* ⚡ **Growing ecosystem** with 1000+ community servers
* 🛡️ **Security-conscious design** with user consent mechanisms
* 📈 **Production ready** for local development, evolving for cloud use

MCP represents a significant step toward truly connected AI assistants that can leverage real-world data and actions through a standardized, secure interface.
