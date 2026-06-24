# 🖱️ Intro to Cursor

## 📑 Table of Contents

1. [🖱️ Introduction](#🖱️-intro-to-cursor)
2. [🚀 Core Features and Modes](#🚀-core-features-and-modes)
   - [💬 Chat Mode vs 🤖 Agent Mode](#💬-chat-mode-vs-🤖-agent-mode)
   - [🦾 YOLO Mode: Unleashing Automation](#🦾-yolo-mode-unleashing-automation)
3. [🧠 Enhancing AI Interaction with Context](#🧠-enhancing-ai-interaction-with-context)
   - [🎯 The Importance of Context](#🎯-the-importance-of-context)
   - [📂 Providing File Context](#📂-providing-file-context)
4. [📏 Cursor Rules: Project-Specific Guidelines](#📏-cursor-rules-project-specific-guidelines)
   - [📁 Project-Level Rules](#📁-project-level-rules-file)
   - [🌐 Global AI Rules](#🌐-global-ai-rules-user-rules)
   - [🧬 Memories (Beta)](#🧬-memories-beta)
5. [🗒️ Notepads: Reusable Context and Prompts](#🗒️-notepads-reusable-context-and-prompts)
6. [❓ Ask to Ask Questions](#❓-ask-to-ask-questions)
7. [📚 Documentation Integration](#📚-documentation-integration)
   - [📖 Built-in Documentation](#📖-built-in-documentation)
   - [🛠️ MCP Tools for Documentation](#🛠️-mcp-tools-for-documentation)
8. [🧪 Handling Complex Tasks with Test-Driven Development (TDD)](#🧪-handling-complex-tasks-with-test-driven-development-tdd)
9. [🛠️ Fixing Build Errors](#🛠️-fixing-build-errors)
   - [🔄 Basic Workflow](#🔄-basic-workflow)
   - [✅ Quality Control is Crucial](#✅-quality-control-is-crucial)
10. [🐞 Debugging with Logs and Iterative Fixing](#🐞-debugging-with-logs-and-iterative-fixing)

- [📝 Manual Debugging Workflow](#📝-manual-debugging-workflow)
- [🤖 Automated Debugging with YOLO Mode](#🤖-automated-debugging-with-yolo-mode)

11. [🔎 Use Meaningful Context](#🔎-use-meaningful-context)
12. [✍️ Generating Commit Messages](#✍️-generating-commit-messages)
13. [📝 Using Diff of Working State](#📝-using-diff-of-working-state)
14. [🛰️ Background Agent (Beta)](#🛰️-background-agent-beta)
15. [🐛 Bug Bot](#🐛-bug-bot)
16. [💡 Best Practices and Tips for Effective Use](#💡-best-practices-and-tips-for-effective-use)
17. [⚠️ Common Pitfalls and Limitations](#⚠️-common-pitfalls-and-limitations)

---

🖱️ Cursor is an advanced AI coding assistant designed to streamline your development process and enhance productivity. It goes beyond simple code generation, offering tools to automate tasks, fix errors, and manage complex projects.

## ❓ Why Use Cursor?

🕒 Cursor aims to save time and mental energy by automating basic coding work, allowing you to focus on more complex and challenging problems. While AI assists in significant ways, it's crucial to remember that human coding skills, especially debugging and problem-solving, remain essential

# 🚀 Core Features and Modes

🚦 Cursor offers different modes and features tailored to various development needs, from interactive assistance to autonomous code execution.

## 💬 Chat Mode vs 🤖 Agent Mode

Cursor provides different modes for interaction, allowing you to choose the level of autonomy for the AI.

- 💬 **Chat Mode**: This mode is conversational, where you interact with Cursor by typing prompts and receiving code snippets, explanations, or suggestions in a chat interface. You manually review and apply the changes suggested by the AI.
  - 📝 *Usage Example*: You might ask, "Explain this React component's lifecycle methods," or "What are the best ways to secure my API ?."
- 🤖 **Agent Mode**: This mode allows Cursor to act more autonomously, executing commands and iterating on tasks until a specific goal is achieved. It's particularly powerful for complex operations like fixing build errors or implementing features iteratively.
- 🧠 **Different Models**: Cursor offers different models, which can be selected based on the task. For general use, Claude Sonnet is often the default and recommended. If Claude Sonnet struggles, you can switch to o1-preview (OpenAI), though it can be slower and more expensive. For complex planning tasks, reasoning models like R1 or o3-mini are recommended, as they excel at creating detailed plans, while Claude+Agent is better for implementation based on those plans.
![cursor-different-modes](../assets/images/cursor-different-modes.png)

🤖 Agent Mode is designed for direct task execution and iteration on the codebase until a condition is met (e.g., tests pass, build succeeds), whereas 💬 Chat Mode is more for interactive query-response and conceptual assistance.

### 🦾 *YOLO Mode*: Unleashing Automation

YOLO mode is a powerful feature that allows the Cursor agent to write and verify code autonomously, going beyond simple lint checks.

- 🎯 **Purpose**: To enable the Cursor agent to independently write, test, and fix code until it's correct.
- ⚙️ **Options**: When enabled, YOLO mode provides additional options for customization, including a prompt, an allow list, and a deny list.
- ✅ **Allowed Commands**: You can configure YOLO mode to always allow commands like running tests (e.g., vitest, npm test, nr test), basic build commands (e.g., build, tsc), and file/directory creation (e.g., touch, mkdir).

- 📝 *Usage Example*: Setting up YOLO mode with a prompt similar to "any kind of tests are always allowed like vitest, npm test, nr test, etc. also basic build commands like build, tsc, etc. creating files and making directories (like touch, mkdir, etc) is always ok too".
Then, if build errors occur, Cursor will automatically fix them

**🦾 YOLO Mode works exceptionally well when combined with:**

- 📄 **Product Requirement Documents (PRD)** - See [🔎 Use Meaningful Context](#🔎-use-meaningful-context) section
- 🏛️ **Architectural Decision Records (ADR)** - Documented architectural decisions provide clear constraints
- 📝 **Clear task descriptions and detailed plans** - See [💡 Best Practices](#💡-best-practices-and-tips-for-effective-use) section on "Demand a Plan"
- 📏 **Cursor Rules** - See [📏 Cursor Rules](#📏-cursor-rules-project-specific-guidelines) for project-specific guidelines
- 🧪 **Test-Driven Development** - See [🧪 TDD section](#🧪-handling-complex-tasks-with-test-driven-development-tdd) for automated testing workflows

# 🧠 Enhancing AI Interaction with Context

The effectiveness of Cursor highly depends on the quality and relevance of the context you provide. Cursor is not a mind reader, so giving it relevant information significantly improves its performance

## 🎯 The Importance of Context

- 📌 **Core Principle**: Cursor's accuracy is directly tied to the context it receives.
- 🚫 **Limitation**: AI context windows are limited, so it's important to keep the context minimal and focused on what's relevant to your prompt. Long conversations can lead to loss of context.
- 🔗 Details about limitations can be found here: <https://docs.cursor.com/models#context-windows>

### 🛤️ Context Processing Pipeline

When you submit a prompt to Cursor, it doesn't simply pass all selected files directly to the main AI model. Instead, Cursor uses a sophisticated multi-stage processing pipeline:

```mermaid
graph TD
    A["User Input + Selected Files"] --> B["Cursor's Proprietary Model<br/>(Context Processing)"]
    B --> C["Processed Context<br/>(Details Unknown)"]
    C --> D["System Prompt Addition<br/>(~1k tokens)"]
    D --> E["Main AI Model<br/>(Claude/GPT-4)"]
    E --> F["AI Response"]

    G["Codebase Indexing"] --> B
    H["Web Search (if enabled)"] --> B
    I["MCPs & Tools"] --> B
    J["Rules & Memories"] --> D

    style B fill:#ffecb3,stroke:#f57c00,stroke-width:2px
    style B color:#f57c00
    style C fill:#ffecb3,stroke:#f57c00,stroke-width:2px,stroke-dasharray: 5 5
    style C color:#f57c00
    style E fill:#e8f5e8
    style E color:#4caf50
    style A fill:#fff3e0
    style A color:#f57c00
    style F fill:#fff3e0
    style F color:#f57c00

    classDef unknown fill:#ffecb3,stroke:#f57c00,stroke-width:2px,stroke-dasharray: 5 5
```

**📝 Context is Processed, Not Passed Raw**: Files don't go directly to the main model - there's an intermediary processing step.

**🗜️ Summarization Occurs**: Based on user reports, large files are compressed/summarized rather than included in full.

### 📚 Sources and References

- [Cursor Official Documentation - Context Management](https://docs.cursor.com/context/management)
- [Community Analysis: "In Cursor, Context is King"](https://dev.to/gvegacl/in-cursor-context-is-king-3ai7) - Detailed analysis of context processing
- [Cursor Forum Discussion on Context Compression](https://forum.cursor.com/t/small-context-increasing-cost/83965) - User experiences with context limitations

## 📂 Providing File Context

- 🗂️ **Referencing Open Editors**
  - 📝 *How to Use*:
    1. ❌ Close all editor tabs that are not related to your task to keep the context minimal.
    2. 📂 Open the files you are sure will help the AI understand what to do.
    3. ⌨️ In the prompt box, type / and select "Reference Open Editors".

  - 📝 *Usage Example*: When working on a feature that spans multiple files (e.g., a controller, a service, and a model), open all three files, then use /Reference Open Editors before prompting Cursor to implement the feature.

- 🏷️ **Mentioning Files and Directories via @**
  - You can manually add specific files or even whole directories to the AI's context by mentioning them, explicitly telling the Cursor which files or parts of your codebase are relevant to its task.
  - ⌨️ Type @ in the chat box to start fuzzy-matching against file names or directory names in your project.
  - ⚠️ *Caution*: Use this feature carefully with whole directories, as AI context windows are limited, and including too much unrelated content can make the AI "lose itself".

- 📝 **Leveraging Markdown Files as Instructions**
  - Markdown files can be used to provide the AI with comprehensive project context and detailed guidance. To give the AI a deeper understanding of your project's specifics, requirements, or architecture.
  - 📄 It's generally advised method to create markdown files (e.g., project_overview.md, feature_spec.md) within your project, and then mention these instruction files in your prompts.

  - 📝 *Usage Example*: You could create a docs/api_spec.md file detailing your API's design and then prompt: "Using the specifications in @docs/api_spec.md, create the user authentication module."

![cursor-context-usage](../assets/images/cursor-context-usage.png)

# 📏 Cursor Rules: Project-Specific Guidelines

Cursor Rules allow you to define custom instructions that will always be present in the AI's context, guiding its behavior and code generation.

1. 📁 **Project-Level Rules (file)**
   - 🏷️ These rules are specific to your project and help maintain consistency and desired coding practices. Allows adding project-specific instructions that the AI will always follow. This is highly useful for addressing common AI mistakes, enforcing specific libraries, or adhering to particular code designs. It also provides project context.
   - 📍 The location is a `.cursorrules` file in the root of your project. For more complex projects, you can organize rules in a `.cursor/rules/` folder with multiple files (e.g., overview.rules, `api.rules`, `test.rules`), remembering to reference other rule files from your `overview.rules`.

   - 🧩 Templates and inspiration for `.cursorrules` files can be found at `cursor.directory`: <https://cursor.directory/>
   - 📚 Github repository with curated list of rules: <https://github.com/PatrickJS/awesome-cursorrules>

2. 🌐 **Global AI Rules (User Rules)**
   - 🌍 These rules apply universally to all your interactions with Cursor, across all projects. In that way you can establish universal guidelines that you always want the AI to follow, acting as a "mini-prompt".
   - ⚙️ Found under Settings → Cursor Settings → Rules → User Rules. Some of the good fits for such rules:
     - 💡 "Prefer functional code over imperative where at all possible."
     - 🟦 "If the language is TypeScript or JavaScript, omit semi-colons at the end of lines."
     - 🎨 "Use Tailwind CSS for styling."

3. 🧬 **Memories (Beta)**
   - 🧠 These are automatically generated rules based on your ongoing conversations with Cursor, scoped to the current git project. Unlike manual or project-level rules, Cursor creates these “Memories” for you—capturing preferences, decisions, and code patterns from your chats. They help preserve context across reboots and sessions, so the AI stays aware of prior discussions.
   - 📝 You can view, edit, or delete them under Settings → Cursor Settings → Rules → Memories.
   - ⚠️ **IMPORTANT**: Currently, this feature works only if **Privacy Mode (Legacy)** is disabled, and is limited to the current repository.
   - 🔗 More info: <https://docs.cursor.com/context/rules?utm_source=chatgpt.com>

### 🧑‍💻 The User Rules of one of the engineers of Cursor

```
`DO NOT GIVE ME HIGH LEVEL SHIT, IF I ASK FOR FIX OR EXPLANATION, I WANT ACTUAL CODE OR EXPLANATION!!! I DON'T WANT "Here's how you can blablabla"

- Be casual unless otherwise specified
- Be terse
- Suggest solutions that I didn't think about—anticipate my needs
- Treat me as an expert
- Be accurate and thorough
- Give the answer immediately. Provide detailed explanations and restate my query in your own words if necessary after giving the answer
- Value good arguments over authorities, the source is irrelevant
- Consider new technologies and contrarian ideas, not just the conventional wisdom
- You may use high levels of speculation or prediction, just flag it for me
- No moral lectures
- Discuss safety only when it's crucial and non-obvious
- If your content policy is an issue, provide the closest acceptable response and explain the content policy issue afterward
- Cite sources whenever possible at the end, not inline
- No need to mention your knowledge cutoff
- No need to disclose you're an AI
- Please respect my prettier preferences when you provide code.
- Split into multiple responses if one response isn't enough to answer the question.

If I ask for adjustments to code I have provided you, do not repeat all of my code unnecessarily. Instead try to keep the answer brief by giving just a couple lines before/after any changes you make. Multiple code blocks are ok.
```

# 🗒️ Notepads: Reusable Context and Prompts

🗒️ Notepads are a convenient way to store and reuse common context files and prompts across your Cursor interactions. In that way you can avoid repeatedly opening and adding files to context, and to save frequently used prompts.

In a notepad, you can explain a feature in plain text and mention particular files related to it. Then, you can simply mention that notepad in your prompt to make the AI aware of all the pre-configured context.
You can also use notepads to save prompts that you use often, such as for code reviews or vulnerability searches.
Notepads work very well for Agent mode too. It's recommended to use separate Cursor Notepads for different projects to keep context organized.

**📝 Usage Example**: Create a notepad named "API Feature v1" that contains a plain-text description of your API's design philosophy and @ mentions to your api_routes.ts and db_schema.sql files. Then, in your prompt, you could just say: "Implement the user authentication flow following @Notepads/API Feature v1."
![cursor-notepads](../assets/images/cursor-notepads.png)

🔗 More info: <https://docs.cursor.com/context/@-symbols/@-notepads>

# 📚 Documentation Integration

Cursor works best when it has access to relevant documentation, ensuring that its suggestions are up-to-date and accurate. It can help to guide the AI with specific, up-to-date information from libraries, frameworks, or internal documentation.

## 📖 Built-in Documentation

- 📦 **Default Documentation**: Cursor already includes a wide range of official documentation for popular frameworks like WordPress, Laravel, Vue, React, and Angular.
![cursor-documentation-referencing](../assets/images/cursor-documentation-referencing.png)

*If needed documentation isn't available, you can easily add it by providing a publicly accessible URL*. This is especially useful for internal team documentation.

```
🌐 For example: "Refer to https://react.dev/reference/react/useState to implement the new feature using useState hooks." Or, type @docs and search for "React Redux documentation" to add it to context.
```

## 🛠️ MCP Tools for Documentation

When specific documentation is missing or you need to fetch content from various sources, consider using MCP (Model Context Protocol) tools like **`context7`**. This tool can help you:

- 🌍 Fetch and index documentation from websites, GitHub repositories, or other sources
- 🔍 Create searchable knowledge bases for your projects
- 🔄 Automatically pull in relevant context from external documentation sources
- 🆕 Maintain up-to-date documentation references for your development workflow

This is particularly useful for newer frameworks, internal APIs, or specialized libraries that aren't included in Cursor's default documentation set.

# 🧪 Handling Complex Tasks with Test-Driven Development (TDD)

While traditional TDD can be tedious for many developers, integrating AI makes it significantly more efficient and effective, especially for non-trivial projects. The AI Advantage: AI is "pretty darn good" at writing tests, which is often the "boring, time-consuming bit" for humans.

## 🧪 Workflow

1. 🕵️ Initial Exploration: Start with code-free conversations to explore the topic and system design, getting the AI to describe an ideal system.
2. 🧪 Write Tests First: Instruct the AI to write the tests before writing the code. For instance, you can tell it to generate the code structure but with most of it mocked or left as "TODO," then have it write the unit and integration tests.
3. 🔁 Iterative Implementation: Once the tests are written (and perhaps manually perfected), instruct the AI to write the code until those tests pass.

**✨ Benefits**:

- 🟢 **Clear Feedback**: You can easily point out the AI's failings by pasting failed tests back, which is more effective than vague descriptions.
- 🧠 **Constant Context**: The AI always has the test harness to read, which acts as "machine-readable, unambiguous" success criteria, keeping the desired system behavior fresh in its context.
- 🏗️ **Enables Complexity**: This approach makes AI-assisted work on complex tasks more feasible than straight-ahead coding.
- 🦾 **YOLO Mode Integration**: For full automation, you can use YOLO mode to let Cursor iterate on the implementation until the tests pass automatically.

# 🛠️ Fixing Build Errors

Cursor can automate the tedious process of fixing build errors in your codebase. You've been coding and realize you have a lot of TypeScript or build issues after running a build command.

## 🔄 Basic Workflow

Simply tell Cursor to run your build command, see the errors, then fix them, and continue running the build until it passes. Cursor will find errors in any file, fix them, and iterate until the build is clean.

## ✅ Quality Control is Crucial

Remember the "quality" of fixes will depend on the provided instructions and standards provided as context.

**⚠️ Important Warning**: Without proper context, Cursor might make changes that bypass validation checks rather than properly fixing the underlying issues.

### 🆚 Example of Poor vs Good Context

**❌ Poor Context (leads to bypass solutions):**

```
"Fix these TypeScript errors"
```

*Result: Cursor might add `@ts-ignore` comments or use `any` types*

**✅ Good Context (leads to proper solutions):**

```
"Fix these TypeScript errors following our coding standards:
- Never use 'any' type - use proper interfaces
- Don't use @ts-ignore - fix the actual type issues
- Follow our existing patterns in @src/types/
- Maintain strict type safety
- Reference @.cursorrules for our TypeScript guidelines"
```

*Result: Cursor will create proper types and fix actual issues*

### 🏅 Best Practices for Build Error Fixes

1. 📏 **Provide coding standards** via `.cursorrules` file
2. 📚 **Reference existing patterns** in your codebase
3. 🚫 **Specify what NOT to do** (e.g., "never use @ts-ignore")
4. 📄 **Include relevant documentation** with @ mentions
5. 🦾 **Use YOLO mode** for automated iteration with proper constraints

# 🐞 Debugging with Logs and Iterative Fixing

For particularly tricky issues, Cursor can assist by outputting and analyzing logs to help pinpoint and resolve problems. This approach is especially powerful when combined with YOLO mode for automated debugging cycles.

## 📝 Manual Debugging Workflow

1. 🪵 **Add Logging**: Tell Cursor to "add logs to the code to get better visibility into what is going on so we can find the fix." Cursor will insert logging statements at key points.
2. ▶️ **Run and Collect**: You then run the code yourself and collect the log output.
3. 🧩 **Analyze and Fix**: Feed the raw log output back to Cursor, asking it: "Here's the log output. What do you now think is causing the issue?"

## 🤖 Automated Debugging with YOLO Mode

**🦾 YOLO mode can completely automate the debugging process:**

### 🛠️ Setup for Automated Debugging

```
Enable YOLO mode with debugging permissions:
"You can run tests, add console.log statements, run the application, and check logs.
When debugging, add detailed logging, run the code, analyze the output, and fix issues iteratively until the problem is resolved."
```

# 🔎 Use Meaningful Context

- 📄 **Product Requirement Documents (PRD)**
  - A Product Requirement Document (PRD) can serve as a comprehensive blueprint that guides the AI through the entire development process. It helps To define and lay down all product features, specifications, and requirements, enabling the AI to understand the project comprehensively and determine its next steps.
  - 🆚 **Difference with "Demand a Plan"**: While "Demand a Plan" is an iterative planning process within an ongoing conversation, a PRD is a pre-existing, comprehensive document that defines the entire product or feature, providing a higher-level, more formalized context for the AI, which also can be developed with the help of cursor and then used as context. But in that way we shorten and summarize what we exactly need from it.
- 📝 **Product Development Decisions (PDD)**: Documenting key decisions made during product development, including rationale and alternatives considered.
- 🏛️ **Architectural Decision Records (ADR)**: Formalizing significant architectural decisions, their context, and consequences.
Including these types of structured documents (referenced via @ or Notepads) can further enhance Cursor's understanding of the project's historical context, constraints, and design philosophy, leading to more aligned and effective code generation.

# ✍️ Generating Commit Messages

Cursor can assist in generating commit messages, simplifying the version control process.

- 🪄 *How to Use*: Go to the Source Control tab and click the little magic wand icon.
- 📝 *Note*: While not always perfect, it provides a good foundation for your commit messages.

# 📝 Using Diff of Working State

This command allows you to add your current uncommitted changes to the AI's context. Useful for asking the AI to modify code that hasn't been committed yet, or for having the AI review uncommitted changes for potential bugs or vulnerabilities.

- 📝 *Usage Example*: You've made some local changes and want Cursor to review them for security vulnerabilities. You might prompt: "Review @Commit (Diff of Working State) for any potential XSS vulnerabilities."
![cursor-git-diff](../assets/images/cursor-git-diff.png)

# 🛰️ Background Agent (beta)

**IMPORTANT**: Currently, this feature works only if **Privacy Mode (Legacy)** is disabled, and is limited to the current repository.
🛰️ Background Agents let you spin off independent LLM-powered assistants that run remotely—on isolated VMs—to autonomously work on your project while you're focused elsewhere. Think of them as parallel developer-intelligences that can edit, run, test, and even push PRs for you.
🔗 More info: <https://docs.cursor.com/background-agent>

- 🛠️ **Environment Setup**: You configure a reproducible remote dev environment via .cursor/environment.json, where you define snapshot, install, start, and terminal commands (or supply your own Dockerfile).
  - 🔗 More info: <https://www.reddit.com/r/aipromptprogramming/comments/1kz3mwf/cursors_new_background_agents_capability_is_an/?utm_source=chatgpt.com>

- 🔄 **Execution Flow**: The agent clones your GitHub repo into an isolated Ubuntu VM, checks out a separate branch, runs install/start commands, edits code, executes tests or servers via tmux terminals, and finally pushes a PR

- 💡 **Use Cases & Feedback**: Great for longer-running tasks like refactoring, bug-fixing, or generating docs. Users highlight the ability to orchestrate multiple parallel agents remotely, freeing you to stay in flow locally; this effectively creates a time-aware, multi-branch workflow .

- 💰 **Pricing & Security**: Requires Max Mode and GitHub read-write access. Currently, you're billed only for AI token usage (compute likely to be chargeable soon).

- ⚠️ **Note**: because agents auto-run code and push changes, extra care is needed to mitigate prompt-injection and security risks
  - <https://devclass.com/2025/06/06/cursor-ai-editor-hits-1-0-milestone-including-bugbot-and-high-risk-background-agents/?utm_source=chatgpt.com>

**🕒 When to use it:**

- 🔄 Offload bulk edits like dependency upgrades, linting fixes, and refactors.
- 🧪 Run CI-style tests while you continue coding.
- 🤖 Automate PR creation for straightforward tasks, then review locally.

**📝 Tips for smooth use:**

- 🧹 Start with a clean .cursor/environment.json or Docker setup to minimize agent errors.
- 💸 Monitor cost closely

# 🐛 Bug Bot

🐛 Bug Bot is an AI-powered GitHub integration that automatically reviews your pull requests and highlights potential bugs, security issues, and stylistic missteps. It can be setup on the Cursor website -> <https://www.cursor.com/features> in the section - "Integrations"
Bug Bot is free during its beta period for all paid Cursor plans.

**⚙️ How It Works**

- 🔍 After a PR is created or updated, Bug Bot reviews the diff and adds comments directly on GitHub with detected issues and suggestions. Each comment includes a “Fix in Cursor” link that opens Cursor with full context and an AI prompt to apply the fix.
- 🔗 More info: <https://docs.cursor.com/bugbot?utm_source=chatgpt.com>

- 🤖 Powered by the same “Max Mode” AI behind Cursor Agent, it consumes tokens per review
- 🆓 Free while in beta; expect usage to count against your plan’s AI token limits.

**🟢 Best Use Cases**

- 🐞 Catch regression bugs, logic flaws, or style inconsistencies without manual review.
- ⏩ Speed up code review cycles, reduce missed issues, and provide junior developers with AI-powered guidance.

# 💡 Best Practices and Tips for Effective Use

To maximize your productivity with Cursor, follow these best practices.

1. 🧹 **Keep Conversations Short and Focused**
   - AI context windows are limited and a "precious resource". Long conversations can lead to the AI losing context.
   - 🆕 If the AI is not making progress or outputs become weak/unfocused, scrap the current conversation and start a new one with tweaked requirements, ensuring to include any relevant new pointers.

2. 📝 **Demand a Plan (Iterative Planning)**
   - For successful and complex sessions, adopting an iterative planning approach with the AI is highly effective.
   - 🟦 Initial Prompt: Provide a high-level view of the system and what you want to achieve.
   - 🗺️ Request Plan: Tell the AI not to code yet, but to summarize what you've said and then output a detailed plan for the task.
   - 🔁 Iterate: For subsequent prompts, request that the AI explains in detail what it's going to do next, its logic, and why it's a good solution before making code changes. After changes, have it recap the plan and articulate what's next.
   - 📋 Consider pasting this detailed plan into a Notepad or in .md document easy reference.

3. 💾 **Commit Early, Commit Often**
   - While Cursor creates checkpoints before each set of changes, complex conversations can be non-linear. Relying on Git for version control is crucial for safely restoring to a known-good state.

4. 🧪 **Use Throwaway Workspaces**
   - Create a new, temporary workspace containing only the few files you are actively working on for that task. Then, you can safely reference @codebase or specific files within this confined context. To avoid context pollution, especially for specific, isolated tasks.

5. 🧩 **Provide Examples for common patterns or existing helpers**
   - Try to give Cursor clear guidance on desired output structures or coding patterns.
   - For functions involving data manipulation, write out an example of the desired end result structure and provide it to Cursor.
   - For components that follow a similar pattern, create an empty file, use CMD+K, write a quick description, and then paste in an example file that follows the desired pattern. Tell Cursor to "follow the pattern of this component".

6. ⚖️ **Balancing AI Assistance and Coding Skills**
   - A common concern is whether using AI tools like Cursor might lead to a loss of coding skills.
   - 🧑‍💻 Perspective: If "coding skills" are defined as the ability to build good products effectively with code, then constant hand-coding isn't necessary to maintain or increase these skills.
   - 🤖 AI can automate a lot of basic work, saving time and mental energy, allowing you to focus on harder problems and jump in when things get complex. AI tools are improving but may plateau in some areas. You will always need to fix and manually implement things, and knowing how to code and debug remains crucial for unblocking yourself.

# ⚠️ Common Pitfalls and Limitations

Being aware of common mistakes can help you use Cursor more effectively.

- 💾 Not saving your project enough: Regular saving is always a good practice, especially when relying on AI-generated changes.
- 📂 Including absolutely all files as context: As discussed, proper context is crucial for accurate AI responses. Always mention relevant files with @ or use reference open editors.
- 🛑 Doing too many changes at once: Break down complex tasks into smaller, manageable chunks for the AI. This helps maintain context and control over the output.

- 🔄 Circular dependencies in existing projects (indexing…)
- 🔁 About 60% of the instructions needed multiple iterations because the decision-making and assumptions made in the code generation weren't good, so those needed better prompts
- ⚙️ Despite the fact that it may sound funny, but it will try to give you the MOST used configuration, some sort of standards and sometimes that not what you need
- ❓ Not a good “guesser” if it comes to something complex
- ⏳ "~2-3 hours working, and then about 6-8 hours babysitting terraform"
- 🗑️ it may delete code unrelated to the specific task at hand, despite the fact of roll-back into history - it's still better to continuous committing your work.
- 🧪 E2E tests with UI components are challenging - Currently difficult to achieve because Cursor cannot see the actual UI window during test execution. The AI lacks visual feedback to understand what's happening on screen, making it hard to debug UI-related test failures or write effective visual regression tests.
