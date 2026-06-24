## 🧩 MCP Gateway: Securely Orchestrate AI Tooling at Scale
Status: Active
Version: 1.0.0
Last updated: 2026-01-21
Owner: Dariusz, Andrii, Marek

The MCP Gateway is Docker’s open-source solution for managing Model Context Protocol (MCP) servers. It acts as a centralized proxy between AI clients and tool servers, simplifying configuration, access control, and lifecycle management.

### 🚀 Why Use MCP Gateway?

- **Centralized Control:** Instead of configuring each AI tool individually, connect them all through a single gateway.
- **Dynamic Server Management:** Automatically starts, routes, and authenticates requests to MCP servers as needed.
- **Consistent Environments:** Runs each server in isolated Docker containers with controlled resources and permissions.

### 🔐 Security & Governance

- **Isolated Execution:** Each MCP server runs in a sandboxed container with restricted privileges and network access.
- **Credential Injection:** Secrets are securely injected at runtime, reducing exposure.
- **Auditability:** Built-in logging and call tracing ensure full visibility into AI tool usage.

### 👥 Team-Wide Deployment

- **Shared Gateway:** Teams can deploy a single MCP Gateway instance to manage all tool servers centrally.
- **Role-Based Access:** Configure different credentials and restrictions per user or agent.
- **Scalable Architecture:** Easily extendable to support large teams and multiple AI agents.

### ⚙️ How to Configure (Quick Overview)

1. **Enable MCP Toolkit** in Docker Desktop or install the Gateway manually.
2. **Browse the MCP Catalog** to select and install servers.
3. **Run the Gateway** using the CLI or background service.
4. **Connect AI clients** (like Claude Code) to the Gateway for seamless tool access.

For full setup instructions and advanced configurations, visit the [official MCP Gateway documentation](https://docs.docker.com/ai/mcp-catalog-and-toolkit/mcp-gateway/).
