# 🔧 Agent Skills

This section covers Agent Skills. A lightweight, open format for extending AI coding assistants with specialized knowledge and workflows. Skills enable agents to gain new capabilities and domain expertise on demand.

## 📑 Table of Contents

- [Skills Catalog](./01-skills-catalog.md)
  _Complete list of plugins and skills for Python, Sentry workflows, TDD, testing, architecture, Stripe, and more._

---

## What Are Agent Skills?

Agent Skills are folders of instructions, scripts, and resources that AI agents can discover and use to perform tasks more accurately and efficiently. At its core, a skill is a directory containing a `SKILL.md` file with metadata and instructions.

```
my-skill/
├── SKILL.md          # Required: instructions + metadata
├── scripts/          # Optional: executable code
├── references/       # Optional: documentation
└── assets/           # Optional: templates, resources
```

Skills solve a fundamental problem: agents are increasingly capable but often lack the context needed for real work. Skills provide:

- **Domain expertise** — Specialized knowledge packaged into reusable instructions
- **New capabilities** — Give agents abilities like creating presentations, analyzing datasets, or building MCP servers
- **Repeatable workflows** — Turn multi-step tasks into consistent, auditable processes
- **Interoperability** — Reuse skills across different compatible agent products

## Why Skills Matter

| Audience                | Benefit                                                                   |
| ----------------------- | ------------------------------------------------------------------------- |
| **Skill authors**       | Build capabilities once, deploy across multiple agent products            |
| **Agent developers**    | Support for skills lets users extend agent capabilities out of the box    |
| **Teams & enterprises** | Capture organizational knowledge in portable, version-controlled packages |

## Supported Platforms

Agent Skills are supported by leading AI development tools including:

- Claude Code
- Cursor
- VS Code (GitHub Copilot)
- OpenAI Codex
- Gemini CLI
- Roo Code
- Goose
- And many more...

---

## How Skills Work

Skills use **progressive disclosure** to manage context efficiently:

### 1. Discovery

At startup, agents scan configured directories and load only the `name` and `description` of each skill—just enough to know when it might be relevant.

### 2. Activation

When a task matches a skill's description, the agent reads the full `SKILL.md` instructions into context. This keeps agents fast while giving access to detailed knowledge on demand.

### 3. Execution

The agent follows the instructions, optionally loading referenced files or executing bundled scripts as needed.

---

## The SKILL.md Format

Every skill starts with a `SKILL.md` file containing YAML frontmatter and Markdown instructions:

```markdown
---
name: pdf-processing
description: Extract text and tables from PDF files, fill forms, merge documents.
---

# PDF Processing

## When to use this skill

Use this skill when the user needs to work with PDF files...

## How to extract text

1. Use pdfplumber for text extraction...
```

### Required Frontmatter

| Field         | Constraints                                                                                  |
| ------------- | -------------------------------------------------------------------------------------------- |
| `name`        | 1-64 characters. Lowercase letters, numbers, hyphens only. Must match parent directory name. |
| `description` | 1-1024 characters. Describes what the skill does and when to use it.                         |

### Optional Frontmatter

| Field           | Purpose                                                                      |
| --------------- | ---------------------------------------------------------------------------- |
| `license`       | License name or reference to bundled license file                            |
| `compatibility` | Environment requirements (intended product, system packages, network access) |
| `metadata`      | Arbitrary key-value mapping for additional properties                        |
| `allowed-tools` | Space-delimited list of pre-approved tools (experimental)                    |

### Body Content

The Markdown body contains skill instructions with no format restrictions. Recommended sections:

- Step-by-step instructions
- Examples of inputs and outputs
- Common edge cases and error handling

---

## Optional Directories

### scripts/

Contains executable code that agents can run. Scripts should be self-contained, include helpful error messages, and handle edge cases gracefully.

### references/

Additional documentation loaded on demand:

- `REFERENCE.md` — Detailed technical reference
- Domain-specific files (`finance.md`, `legal.md`, etc.)

Keep individual files focused—smaller files mean less context usage.

### assets/

Static resources like templates, images, diagrams, and data files.

---

## Progressive Disclosure Best Practices

Structure skills for efficient context usage:

| Layer            | Token Budget | Content                                                                   |
| ---------------- | ------------ | ------------------------------------------------------------------------- |
| **Metadata**     | ~100 tokens  | `name` and `description` loaded at startup for all skills                 |
| **Instructions** | <5000 tokens | Full `SKILL.md` body loaded when skill is activated                       |
| **Resources**    | As needed    | Files from `scripts/`, `references/`, `assets/` loaded only when required |

**Recommendations:**

- Keep `SKILL.md` under 500 lines
- Move detailed reference material to separate files
- Use relative paths for file references
- Avoid deeply nested reference chains

---

## Installing Skills

### Claude Code Marketplace

```bash
/install <plugin-name>
```

### Manual Installation

Clone the skill repository to your local skills directory:

```bash
# Claude Code
~/.claude/skills/

# Cursor
.cursor/skills/
```

---

## 🔗 Related Resources

- [Agent Skills Specification](https://agentskills.io/specification) — Complete format specification
- [Agent Skills Integration Guide](https://agentskills.io/integrate-skills) — Add skills support to your agent
- [Example Skills](https://github.com/anthropics/skills) — Official example skills from Anthropic
- [Authoring Best Practices](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices) — Writing effective skills

---

> **💡 Tip:** The Agent Skills format was originally developed by Anthropic, released as an open standard, and has been adopted by a growing ecosystem of agent products. View the [open specification on GitHub](https://github.com/agentskills/agentskills).
