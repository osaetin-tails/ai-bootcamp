# 🤖 AI-Powered Tooling

This section covers essential AI-powered tools and platforms that enhance development workflows, research capabilities, and AI application development. Each tool serves different purposes in the modern AI development ecosystem.

## 📑 Table of Contents

- [🔧 AI Coding Assistants](#🔧-ai-coding-assistants)
  - [🔗🖱️ Cursor](#🔗🖱️-cursor)
  - [🔗🤖 GitHub Copilot](#🔗🤖-github-copilot)
- [🤖 Repository Automation](#🤖-repository-automation)
  - [🔗🤖 GitHub Repo Agent](#🔗🤖-github-repo-agent)
  - [🛰️ Cursor Background Agent](#🛰️-cursor-background-agent)
- [🏗️ AI Development Platforms](#🏗️-ai-development-platforms)
  - [🦜 LangChain and LangGraph](#🦜-langchain-and-langgraph)
  - [🤗 Hugging Face](#🤗-hugging-face)
- [📚 Research & Analysis Tools](#📚-research--analysis-tools)
  - [📓 NotebookLM](#📓-notebooklm)
- [🎨 Design & UI Generation](#🎨-design--ui-generation)
  - [🖼️ v0-dev](#🖼️-v0-dev)
- [🔌 MCP (Model Context Protocol) Tools](#-mcp-model-context-protocol-tools)


### 🔧 AI Coding Assistants

---

#### [🔗🖱️ Cursor](./cursor.md)

> **Advanced AI coding assistant with Chat, Agent, and YOLO modes for streamlined development.**

Cursor is a complete IDE built around AI-first development, offering three distinct interaction modes: Chat for conversational assistance, Agent for autonomous multi-step tasks, and YOLO for automated code execution.
It provides intelligent code completion, real-time error fixing, automated debugging, and context-aware suggestions.
**Key features:**

- Sophisticated context management
- Project-specific AI rules
- Background agents for long-running tasks
- Seamless integration with version control

---

#### [🔗🤖 GitHub Copilot](./github-copilot.md)

> **GitHub's native AI coding assistant with deep integration into popular IDEs and GitHub workflows.**

GitHub Copilot is an AI-powered coding assistant that integrates as a plugin into popular IDEs like VS Code, JetBrains, and others.
It offers similar capabilities to Cursor with Chat, Edit, and Agent modes for different types of coding assistance.
**Key features:**

- Intelligent code completion
- Real-time suggestions
- Automated debugging
- Context-aware code generation

---

### 🤖 Repository Automation

---

#### [🔗🤖 GitHub Repo Agent](./github-repo-agent.md)

> **Fully autonomous AI agent that operates directly on GitHub repositories, analyzing issues and implementing code changes automatically.**

- 🕒 **When to use:** Automating routine development tasks, handling simple bug fixes, implementing well-defined features from clear requirements
- 🗂️ **Where to use:** GitHub repositories with CI/CD pipelines, teams with clear PRDs/ADRs, automated development workflows

---

#### 🛰️ Cursor Background Agent

> **Independent AI assistants that run remotely on isolated VMs to autonomously work on your project while you focus elsewhere.**

- 🕒 **When to use:** Long-running tasks like refactoring, bulk edits, dependency upgrades, generating documentation, CI-style testing
- 🗂️ **Where to use:** Projects with clear requirements, automated workflows, tasks that can run independently while you continue coding locally
- 🔗 **Link:** [🔗🛰️ Cursor Background Agent](./cursor.md#🛰️-background-agent-beta)

---

### 🏗️ AI Development Platforms

---

#### 🦜 LangChain and LangGraph

> **Frameworks for building sophisticated LLM-powered applications with modular components and stateful AI agents.**

- 🕒 **When to use:** Building complex AI chatbots, RAG systems, multi-step workflows, or autonomous agents
- 🗂️ **Where to use:** Backend services, AI application development, enterprise automation, research projects
- 🔗 **Link:** [🔗🦜 LangChain and LangGraph](./langchain-and-langraph.md)

---

#### 🤗 Hugging Face

> **The "GitHub for AI" - comprehensive platform with pre-trained models, datasets, and collaborative AI development tools.**

- 🕒 **When to use:** Need pre-trained models, fine-tuning, or deploying ML models quickly
- 🗂️ **Where to use:** Machine learning projects, NLP tasks, computer vision, model experimentation, production deployments
- 🔗 **Link:** [🔗🤗 Hugging Face](./hugging-face.md)

---

### 🎯 AI Development Frameworks

---

#### 🚀 BMAD Method

> **Universal human-AI collaboration framework with 19+ specialized agents for scale-adaptive software development.**

- 🕒 **When to use:** Need structured AI-augmented development workflows, managing projects from bug fixes to enterprise systems, multi-agent collaboration for complex tasks
- 🗂️ **Where to use:** Greenfield/brownfield projects, agile teams, CLI-based development, game development, creative ideation sessions
- 🔗 **Link:** [🔗🚀 BMAD Method](./bmad-method.md)

---

### 📚 Research & Analysis Tools

---

#### 📓 NotebookLM

> **Google's AI-powered research assistant for source-grounded document analysis and interactive insights.**

- 🕒 **When to use:** Analyzing large documents, academic research, creating audio summaries, extracting insights from PDFs
- 🗂️ **Where to use:** Academic research, legal document review, business intelligence, content creation, knowledge synthesis
- 🔗 **Link:** [🔗📓 NotebookLM](./notebook-lm.md)

---

### 🎨 Design & UI Generation

---

#### 🖼️ v0-dev

> **AI-powered UI component generator that creates React components from text descriptions and design prompts.**

- 🕒 **When to use:** Rapid prototyping, creating UI components from descriptions, design system implementation, converting designs to code
- 🗂️ **Where to use:** React/Next.js projects, component libraries, design systems, frontend development, UI/UX prototyping
- 🔗 **Link:** [🔗🖼️ v0-dev](https://v0.dev/)

---

### 🔌 MCP (Model Context Protocol) Tools


**🔗 MCP Gateway:** We suggest using the MCP Gateway to manage all your MCP servers securely and efficiently. It centralizes configuration, handles authentication, and runs each tool in isolated containers — perfect for improving security.
Readmore: [🚪 MCP Gateway](./03-mcp/03-mcp-gateway.md)

---

#### 🧠 Context7

> **Fetch and index documentation from websites, GitHub repositories, and other sources to create searchable knowledge bases.**

- 🕒 **When to use:** Missing documentation integration, newer frameworks not in default docs, internal APIs and specialized libraries
- 🗂️ **Where to use:** Development workflows needing external documentation, custom knowledge bases, up-to-date reference maintenance
- 🔗 **Link:** [🔗🧠 Context7 Webpage](https://context7.com/)

---

#### 🎨 Figma MCP Server

> **Read component and layout data from Figma files for design-to-code workflows.**

- 🕒 **When to use:** Design system implementation, UI component generation, design handoff
- 🗂️ **Where to use:** Frontend development, design systems, component libraries
- 🔗 **Link:** [🔗🎨 Documentation](https://developers.figma.com/docs/figma-mcp-server)

---

#### 🎨 Chrome DevTools MCP

> **Connect AI coding agents to Chrome for real-time debugging, performance audits, and layout inspection.**

- 🕒 **When to use:** Debugging web pages, verifying code changes, diagnosing network errors, simulating user behavior, auditing performance
- 🗂️ **Where to use:** AI-assisted frontend development, browser-based testing, performance optimization workflows
- 🔗 **Link:** [🔗🎨 Documentation](https://developer.chrome.com/blog/chrome-devtools-mcp)

---

#### 🧪 Playwright MCP Server

> **Enable LLMs to interact with web pages using structured accessibility snapshots instead of screenshots.**

- 🕒 **When to use:** Browser automation, AI agent integration, deterministic UI testing
- 🗂️ **Where to use:** LLM tooling, frontend testing frameworks, MCP client environments
- 🔗 **Link:** [🔗🧪 Repository](https://github.com/microsoft/playwright-mcp)

---

#### 🧠 Storybook Addon MCP

> **Expose UI component metadata via MCP server to help AI agents write and test stories automatically.**

- 🕒 **When to use:** AI-assisted story generation, component documentation, design-to-code automation
- 🗂️ **Where to use:** Frontend development, Storybook environments, component libraries
- 🔗 **Link:** [🔗🧠 Documentation](https://storybook.js.org/addons/@storybook/addon-mcp)

---

#### 📝 Mermaid MCP Server

> **Render Mermaid diagrams to SVG/PNG from text descriptions via AI.**

- 🕒 **When to use:** Documentation generation, flowchart creation, technical diagram automation
- 🗂️ **Where to use:** Technical documentation, system design, process visualization
- 🔗 **Link:** [🔗📝 Documentation](https://docs.mermaidchart.com/ai/mcp-server)

---

#### 🏷️ Atlassian MCP Server

> **Search, retrieve, and create issues/docs in Jira and Confluence through AI.**

- 🕒 **When to use:** Project management automation, documentation generation, issue tracking
- 🗂️ **Where to use:** Agile workflows, team documentation, project coordination
- 🔗 **Link:** [🔗🏷️ Documentation](https://www.atlassian.com/platform/remote-mcp-server)

---

#### 🔧 GitHub MCP Server

> **Connect AI agents to GitHub for repository access, issue tracking, code analysis, and workflow automation.**

- 🕒 **When to use:** Repository management, CI/CD monitoring, code review, team collaboration
- 🗂️ **Where to use:** AI-powered development environments, IDEs with MCP support, GitHub-integrated workflows
- 🔗 **Link:** [🔗🔧 Documentation](https://github.com/github/github-mcp-server)


---


📦 **Pro tip:** Many MCP servers are available as Docker containers or can be added to Cursor's `mcp.json` with one line.

🛠️ **Need more?** Browse [🔍 Docker MCP Catalog](https://hub.docker.com/search?q=mcp&type=image) or [🧰 Cursor Tools](https://www.cursor.sh/tools).
