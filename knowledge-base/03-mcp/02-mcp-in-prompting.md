# 🚀 Leveraging MCP for Advanced Prompting: Research, ADRs, and PRDs
Status: Active
Version: 1.0.0
Last updated: 2026-01-21
Owner: Dariusz, Andrii, Marek

Model Context Protocol (MCP) transforms prompting from static conversation into dynamic, tool-assisted workflows. AI assistants gain access to live data sources like codebases, issue trackers, and documentation, enabling single prompts to trigger complex research and document generation like Architecture Decision Records (ADRs) and Product Requirement Documents (PRDs) through automated data gathering and synthesis.

## 📋 Table of Contents

- [🤖 What is MCP-Enhanced Prompting?](#🤖-what-is-mcp-enhanced-prompting)
- [🔍 Deep Research with MCP Tools](#🔍-deep-research-with-mcp-tools)
- [🏗️ Crafting Architecture Decision Records (ADRs)](#🏗️-crafting-architecture-decision-records-adrs)
- [📄 Generating Product Requirement Documents (PRDs)](#📄-generating-product-requirement-documents-prds)
- [💡 Example Workflow: From Research to ADR](#💡-example-workflow-from-research-to-adr)
- [🔌 Integrating with General-Purpose Assistants](#🔌-integrating-with-general-purpose-assistants)
- [✅ Best Practices for MCP Prompting](#✅-best-practices-for-mcp-prompting)

## 🤖 What is MCP-Enhanced Prompting?

While traditional prompting is static, **MCP-enhanced prompting** transforms your instructions into dynamic, tool-assisted workflows. By referencing the tools available through the [Model Context Protocol (MCP)](./01-mcp-basics.md), you can instruct an AI to actively seek out real-time information from your project's ecosystem.

Your prompt becomes a high-level command for an agent. For example, instead of asking, "What do you know about our API?", you can direct the AI: "Use the `api_docs_retriever` tool to summarize the v2 endpoints for our billing service."

## 🔍 Deep Research with MCP Tools

MCP is a game-changer for technical research. By combining multiple tools in a single prompt, you can automate the process of gathering and synthesizing information from various sources.

**🛠️ Common Research Tools:**

- `codebase_search`: To find relevant code snippets, classes, or functions.
- `issue_tracker_query`: To get context from Jira, GitHub Issues, etc.
- `documentation_retriever`: To pull from Confluence, project wikis, or `docs/` folders.
- `web_search`: For external information, libraries, and best practices.

> **📝Note**: The tool names mentioned throughout this article are illustrative examples. Your actual tool names and capabilities will depend on the specific MCP servers you have configured in your environment. Popular AI coding assistants like GitHub Copilot and Cursor provide many built-in tools with similar functionality, though their implementation details and performance characteristics may vary.*

**📝 Example Research Prompt:**

```
"Research the current authentication flow in our application.
1. Use the `codebase_search` tool to find the main authentication services and middleware.
2. Use `issue_tracker_query` to find any open bugs or feature requests related to 'login' or 'SSO'.
3. Use `documentation_retriever` to find our official auth security guidelines.
Summarize your findings, highlighting key components, potential issues, and compliance gaps."
```

This prompt instructs the AI to perform a multi-step investigation, giving you a comprehensive overview in minutes instead of hours.

## 🏗️ Crafting Architecture Decision Records (ADRs)

Creating a well-reasoned ADR requires gathering context, evaluating alternatives, and documenting the decision. MCP streamlines this by empowering the AI to collect the necessary data.

**📝 Example ADR Prompt:**

```
"Create an ADR for adopting a new caching strategy (Redis vs. Memcached).
1. Use `web_search` to compare the pros and cons of Redis and Memcached for our use case (session storage).
2. Use `codebase_search` to identify all current code locations that would need to be refactored.
3. Use `performance_metrics_fetcher` to get the current p95 latency for API endpoints that will be affected.
4. Use the `adr_template_generator` to create a new ADR file.
5. Populate the ADR with the context, a summary of the alternatives, and recommend Redis, justifying the decision with the data you've gathered."
```

## 📄 Generating Product Requirement Documents (PRDs)

PRDs bridge the gap between business needs and technical implementation. An AI with MCP tools can help draft a PRD by pulling information directly from user stories, technical discussions, and existing systems.

**🛠️ Common PRD Tools:**

- `issue_tracker_query`: To pull user stories, epics, and acceptance criteria from Jira or a similar tool.
- `api_docs_retriever`: To understand how the new feature will integrate with existing APIs.
- `prd_template_generator`: To structure the document correctly.

*Note: These are example tool names. Your available tools will vary based on your MCP setup.*

**📝 Example PRD Prompt:**

```
"Draft a PRD for the new 'User Profile Picture Upload' feature.
1. Use `issue_tracker_query` to get the user story and acceptance criteria for ticket 'FEAT-123'.
2. Use `api_docs_retriever` to check the existing '/users/{id}' endpoint to see where the profile picture URL will be stored.
3. Use the `prd_template_generator` to create the document.
4. Fill out the sections for Problem Statement, User Stories, Acceptance Criteria, and Technical Considerations based on your findings."
```

## 💡 Example Workflow: From Research to ADR

Here’s how you can chain prompts together to complete a complex task:

1. 🕵️‍♂️ **Initial Research Prompt**:
    "My goal is to improve our application's search performance. Use `codebase_search` and `documentation_retriever` to investigate our current search implementation. Identify the main components and any documented performance bottlenecks."

2. 🔄 **Follow-up Prompt (after AI returns results)**:
    "Based on your findings, it seems our custom search logic is slow. Use `web_search` to research two alternative search technologies: Elasticsearch and Algolia. Compare them on cost, ease of implementation, and scalability for a multi-tenant SaaS application."

3. 📝 **ADR Generation Prompt**:
    "Excellent comparison. Now, create an ADR recommending Elasticsearch. Use the `adr_template_generator` and populate it with the context from our previous conversations. Justify the decision based on its open-source nature and scalability."

## 🔌 Integrating with General-Purpose Assistants

Currently, general-purpose assistants like OpenAI ChatGPT and Gemini provide the ability to connect to external tools and data sources, greatly expanding their usefulness for deep research and workflow automation. For example, OpenAI ChatGPT now offers **native support for MCP servers**, allowing you to register and use your own (or pre-existing) MCP-powered tools directly within ChatGPT or via the OpenAI API.

As described in the [OpenAI MCP documentation](https://platform.openai.com/docs/mcp):

1. **Register MCP Servers**: You can register your MCP server endpoints in the OpenAI platform. OpenAI will automatically discover and list the available tools from each server.
2. **Automatic Tool Discovery**: When using ChatGPT or the OpenAI API, the model is aware of all registered MCP tools and can invoke them as needed, just like built-in tools.
3. **Seamless Tool Use**: When the model determines a tool is needed, it sends a request to the MCP server, receives the result, and incorporates it into its response—all handled transparently by OpenAI.
4. **Unified Experience**: MCP tools can be used alongside OpenAI's native tools, and your prompts work the same way regardless of the tool's origin.

For platforms that do not yet support MCP natively, you can still integrate MCP by building a bridge application that connects to your MCP servers, translates tool schemas, and manages tool execution and results.

This approach enables you to combine the reasoning power of LLMs like ChatGPT or Gemini with the real-time, contextual capabilities of your own MCP-enabled tools and data sources.

### 🛡️ Setting up Private Data Integration

For organizations wanting to integrate private documents or data sources with ChatGPT using MCP:

1. 📤 **Upload a PDF to a vector store** (e.g., via OpenAI API)
2. 🛠️ **Build an MCP server** that exposes `search` and `fetch` tools for that store
3. 🔗 **Register your MCP server** in ChatGPT/Gemini/... settings or via API
4. 🤖 **Use deep research models** in ChatGPT/Gemini/... to query your private data

**🔒 Security and safety:**

- ⚠️ Only connect to MCP servers you trust. Malicious servers can access, send, and receive data, and may attempt prompt injection.
- 🔑 Use OAuth and proper authentication for sensitive data ([see MCP auth docs](https://modelcontextprotocol.io/specification/2025-03-26/basic/authorization)).
- 🛡️ Only expose the minimum required tools (typically `search` and `fetch` for deep research).

**🧪 Testing and connecting:**

- 🧪 You can test your MCP server in the OpenAI prompts dashboard or via the API.
- ⚙️ For ChatGPT, import your MCP server in settings, connect it in the Connectors tab, and use it in deep research mode.

For full details, code samples, and step-by-step instructions, see the official [OpenAI MCP documentation](https://platform.openai.com/docs/mcp).

## ✅ Best Practices for MCP Prompting

- 🎯 **Be Specific**: While capable MCP agents should intelligently infer which tools to use from context (e.g., "Look at the code" should trigger `codebase_search`), being specific can be more efficient and ensures you get exactly what you want. `Use codebase_search` is clearer than `Look at the code`, especially when multiple tools could serve the same purpose.
- 🧩 **Break Down Complex Tasks**: Use numbered lists to guide the AI through a multi-step process.
- 🎯 **Set clear goal**: Give the AI a clear goal (e.g., "My goal is to improve performance..."). This helps it make better decisions when using tools.
- 🔁 **Iterate**: Start with a broad research prompt and refine your request in follow-up prompts based on the AI's output.
- 👀 **Trust but Verify**: Always review the output. The AI is a powerful assistant, but the final responsibility for the accuracy and quality of any document rests with you.
