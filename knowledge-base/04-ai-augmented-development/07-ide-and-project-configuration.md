# 🛠️ IDE Configuration

Setting up your IDE properly for AI-powered development is crucial for maximizing productivity and code quality. A well-configured environment ensures AI tools understand your project context, coding standards, and business requirements, leading to more accurate suggestions and seamless integration into your development workflow.

## 📑 Table of Contents

- [🚀 Why Proper IDE Configuration Matters](#🚀-why-proper-ide-configuration-matters)
- [🛠️ Key Configuration Areas](#🛠️-key-configuration-areas)
- [📋 Rules/Instructions for AI-Powered Development](#📋-rulesinstructions-for-ai-powered-development)
  - [🎯 Why Rules and Instructions Matter](#🎯-why-rules-and-instructions-matter)
  - [⚙️ How They Work](#️⚙️-how-they-work)
  - [🌟 Best Practices](#🌟-best-practices)
  - [📝 Examples](#📝-examples)
- [🔗 Integration with Model Context Protocol (MCP)](#🔗-integration-with-model-context-protocol-mcp)
- [📚 Documentation Structure for AI Navigation](#📚-documentation-structure-for-ai-navigation)
- [🕐 Project Setup](#🕐-project-setup)
- [✅ What to Do and What to Avoid](#✅-what-to-do-and-what-to-avoid)
- [📚 External resources](#📚-external-resources)

## 🚀 Why Proper IDE Configuration Matters

- **🎯 Enhanced AI Understanding** - AI provides contextually relevant suggestions aligned with your project
- **⚡ Improved Productivity** - Less time correcting suggestions, more time building features
- **🛡️ Consistent Code Quality** - AI-generated code follows team standards automatically
- **🔄 Seamless Integration** - AI works with existing tools and resources via MCP servers

## 🛠️ Key Configuration Areas

- **📋 Custom Rules/Instructions** - Project-specific guidelines for AI behavior
- **🔗 MCP Servers** - Connections to external tools and APIs
- **📄 Document templates** - Predefined structures for common documents like PRD, ADRs, ...
- **📁 Project Structure** - File organization and architectural pattern recognition
- **📚 Documentation Index** - Central navigation system for AI to understand project documentation

## 📋 Rules/Instructions for AI-Powered Development

Modern AI-powered IDEs allow you to define custom rules/instructions that guide AI behavior throughout your development workflow. These configurations help AI tools understand your project's context, coding standards, and architectural decisions, resulting in more accurate and consistent assistance.

### 🎯 Why Rules and Instructions Matter

- 🟢 **Consistency**: Ensure AI suggestions align with your team's coding standards and project conventions
- 🧠 **Context Awareness**: Provide AI with domain-specific knowledge about your codebase and business logic
- 🛡️ **Quality Control**: Reduce irrelevant suggestions and focus AI assistance on what matters most
- 🚀 **Productivity**: Minimize back-and-forth corrections by establishing clear guidelines upfront

### ⚙️ How They Work

Rules and instructions act as persistent context that AI models reference when generating code, explanations, or suggestions. They can specify:

- 🏗️ Coding patterns and architectural constraints
- 🏷️ Naming conventions and style preferences
- 🧩 Framework-specific best practices
- 📦 Project-specific context and requirements
- 🧪 Testing approaches and documentation standards

### 🌟 Best Practices

- 🎯 **Keep them focused**: Prioritize rules that have the biggest impact on code quality
- 🔄 **Update regularly**: Evolve rules as your codebase and standards change
- 📝 **Be specific**: Clear, actionable instructions work better than vague guidelines
- 🧪 **Test effectiveness**: Monitor how well AI follows your rules and adjust accordingly

### ⚙️ Configuration documentation

Review the documentation for your specific IDE or AI tool to understand how to set up rules and instructions. Here are some useful links:

- **Cursor Rules**: [Cursor Rules Documentation](https://docs.cursor.com/context/rules)
- **GitHub Copilot Custom Instructions**: [GitHub Copilot Custom Instructions](https://docs.github.com/en/copilot/how-tos/custom-instructions)
- **VS Code Copilot Customization**: [VS Code Copilot Customization](https://code.visualstudio.com/docs/copilot/copilot-customization)

### 📝 Examples

#### 🗂️ Comprehensive Rule Configuration Examples

**🖱️ Cursor Rules (.cursorrules)**:

```
# General Development Rules
- Use TypeScript strict mode with no implicit any
- Prefer composition over inheritance
- Follow SOLID principles and clean architecture patterns
- Use meaningful variable and function names that express intent

# Component Development
- Prefer functional components with hooks over class components
- Use React.memo() for performance optimization when appropriate
- Props should be typed with interfaces, not types
- Components should have single responsibility and be under 200 lines

# Testing Guidelines
- Write unit tests for all utility functions and hooks
- Use React Testing Library for component tests
- Test files should follow *.test.ts or *.spec.ts naming
- Achieve minimum 80% code coverage for critical business logic
- Mock external dependencies and API calls in tests

# File Organization & Naming
- Use kebab-case for file and folder names
- Components should be in PascalCase files (UserProfile.tsx)
- Utilities and helpers use camelCase (userHelpers.ts)
- Constants use SCREAMING_SNAKE_CASE in dedicated files

# API & Data Handling
- Use async/await instead of Promise.then() chains
- Implement proper error boundaries for React components
- Use React Query or SWR for data fetching and caching
- Validate API responses with Zod or similar schema validation

# Code Quality & Performance
- Avoid any type usage, prefer proper TypeScript types
- Use ESLint and Prettier configurations from project root
- Implement lazy loading for large components and routes
- Use React.Suspense for asynchronous component loading
```

**🤖 GitHub Copilot Custom Instructions**:

```
# Code Generation Guidelines
When writing code:
- Generate TypeScript interfaces for all data structures
- Include JSDoc comments for public functions and complex logic
- Follow the project's existing architectural patterns
- Suggest performance optimizations when applicable

# Testing Assistance
When creating tests:
- Generate comprehensive test suites with setup/teardown
- Include edge cases and error scenarios
- Use factory functions for test data creation
- Write descriptive test names that explain the scenario

# Refactoring Operations
When refactoring:
- Maintain existing public API contracts
- Suggest breaking changes only when necessary
- Provide migration guides for API changes
- Consider backward compatibility implications

# Documentation Tasks
When documenting:
- Generate README files with installation and usage examples
- Create API documentation with request/response examples
- Include troubleshooting sections for common issues
- Write inline comments for complex business logic only
```

**🧩 Advanced Configuration with Context Sections**:

```
# Project Context
This is a React TypeScript application using:
- Next.js 14 with App Router
- Tailwind CSS for styling
- Prisma ORM with PostgreSQL
- NextAuth.js for authentication

# Business Logic Rules
- User permissions follow role-based access control (RBAC)
- All financial calculations must use decimal.js library
- Audit logs required for data modification operations
- Multi-tenant architecture with org-level data isolation

# Security Guidelines
- Validate all user inputs on both client and server
- Use environment variables for sensitive configuration
- Implement rate limiting for API endpoints
- Follow OWASP security best practices

# Performance Requirements
- Pages should load under 2 seconds on 3G
- Images must be optimized and use Next.js Image component
- Implement virtualization for lists over 100 items
- Use React.memo and useMemo for expensive computations
```

**🤖 AI Agent Configuration Example**:

```
---
mode: 'agent'
tools: ['githubRepo', 'codebase']
description: 'Generate a new React form component'
---

Your goal is to generate a new React form component based on the templates in #githubRepo contoso/react-templates.

Ask for the form name and fields if not provided.

Requirements for the form:
* Use form design system components: [design-system/Form.md](../docs/design-system/Form.md)
* Use `react-hook-form` for form state management:
    * Always define TypeScript types for your form data
    * Prefer *uncontrolled* components using register
    * Use `defaultValues` to prevent unnecessary rerenders
* Use `yup` for validation:
    * Create reusable validation schemas in separate files
    * Use TypeScript types to ensure type safety
    * Customize UX-friendly validation rules

# Operation Types:
- GENERATE: Create new components from templates
- TEST: Generate comprehensive test suites
- REFACTOR: Improve existing code structure
- DOCUMENT: Generate API docs and examples
```

## 🔗 Integration with Model Context Protocol (MCP)

Rules and instructions work seamlessly with MCP servers, enabling AI tools to access external resources and maintain context across different tools and platforms. This integration allows for:

- 🔄 **Cross-tool consistency**: Same rules applied across different AI-powered tools
- 🌐 **External data access**: Integration with design tools (Figma), documentation systems, or APIs
- 🧠 **Enhanced context**: Real-time access to project metadata, dependencies, and external resources
- 🤖 **Workflow automation**: Automated diagram generation (Mermaid), documentation updates, and code reviews

You can define in your IDE configuration which MCP servers are used, this config must be part of your project repository to ensure all team members use the same context - e.g. in `.vscode/mcp.json`:

```json
{
  "servers": {
    "context7": {
      "url": "https://mcp.context7.com/mcp"
    },
    "github": {
      "url": "https://api.githubcopilot.com/mcp"
    },
    "mermaid": {
      "command": "npx",
      "args": ["-y", "mcp-mermaid"]
    }
  }
}
```

## 📚 Documentation Structure for AI Navigation

A well-organized documentation structure is essential for AI tools to understand your project and provide contextually relevant assistance. Proper documentation indexing helps AI navigate your codebase, understand architectural decisions, and maintain consistency across your project.

### 🗂️ Documentation Organization

For comprehensive guidance on setting up documentation systems, see [📚 Documentation](../04-ai-augmented-development/03-documentation.md). Here's a quick reference for AI-friendly documentation structure:

**Essential Documentation Types:**

- **📋 Central Documentation Index** - Map of all documentation types and locations
- **📄 Product Requirements (PRDs)** - Feature specifications and business context
- **🏗️ Architecture Decisions (ADRs)** - Technical decisions and rationale
- **🚀 API Documentation** - Endpoint specifications and integration guides
- **📝 How-to Guides** - Troubleshooting and implementation guides

### 🧭 AI Navigation Setup

Configure your IDE to help AI tools understand your documentation structure:

**📝 Example documentation index in IDE rules:**

```
# Documentation Structure for AI Reference
Our project documentation follows this structure:
- `/docs/templates/` - Templates for common documents like PRDs, ADRs, etc. which are referenced in `.cursorrules` or similar config files
- `/docs/prd/` - Product Requirements Documents
- `/docs/adr/` - Architecture Decision Records
- `/docs/task/` - Copies of tasks and user stories if access throug MCP is not possible
- `/docs/api/` - API Documentation and OpenAPI specs
- `/docs/howto/` - Troubleshooting and How-to Guides
- `/docs/changelog/` - Release Notes and Version History

# Cross-referencing Rules
- PRDs must reference related ADRs: `[ADR-001](../adr/ADR-001-decision-title.md)`
- ADRs must link to implementing PRDs: `[PRD-123](../prd/PRD-123-feature-name.md)`
- API docs must reference related how-to guides
- Use consistent linking format: `[Document Type #ID](path/to/document.md)`

# AI Usage Guidelines
When creating or updating documentation:
- Always check existing documentation index before creating new docs
- Maintain cross-references between related documents
- Update the central index when adding new documentation
- Follow established naming conventions and templates
```

## 🕐 Project Setup

Here's a proven timeline for setting up AI-powered development environments:

1. **📋 Define Architecture & Standards**

   - Choose tech stack, frameworks, and architectural patterns
   - Establish coding conventions and project structure
   - Define security requirements and compliance needs

2. **⚙️ Configure Basic IDE Rules**

   - Create initial `.cursorrules` or equivalent configuration
   - Set up basic coding standards and naming conventions
   - Configure language-specific rules and linting preferences

3. **🔗 Set Up MCP Servers**

   - Configure connections to external tools (GitHub, Figma, documentation systems)
   - Set up project-specific MCP servers for enhanced context
   - Test MCP integrations and validate connectivity

4. **📁 Establish Documentation Structure**

   - Create documentation index and navigation system
   - Set up templates for PRDs, ADRs, and technical documentation
   - Configure AI rules for documentation generation and maintenance

5. **🧪 Test & Validate Configuration**
   - Test AI suggestions against your established rules
   - Validate MCP server functionality with real use cases
   - Check documentation generation and cross-referencing

### 📋 Configuration Checklist

Use this checklist to ensure complete IDE setup:

- [ ] **Basic Rules**: Coding standards, naming conventions, framework preferences, linting rules
- [ ] **Security Guidelines**: Input validation, secret management, compliance requirements
- [ ] **Testing Standards**: Test structure, coverage requirements, mocking strategies
- [ ] **Documentation Rules**: Template usage, cross-referencing, update requirements
- [ ] **MCP Servers**: External tool connections, API integrations, workflow automations
- [ ] **Team Sharing**: Configuration files in version control, onboarding documentation
- [ ] **Validation**: Test AI suggestions, verify MCP connectivity, check documentation generation

### 🎯 Setup Flow Visualization

```mermaid
graph TD
    A["🚀 Project Start"] --> B["📋 Define Architecture & Standards"]
    B --> C["⚙️ Configure Basic IDE Rules"]
    C --> D["🔗 Set Up MCP Servers"]
    D --> E["📁 Establish Documentation Structure"]
    E --> F["🧪 Test & Validate Configuration"]
    F --> G["📋 Configuration Checklist"]
    G --> H["✅ Ready for Development"]

    H --> I["🔄 Ongoing Refinement"]
    I --> C

    style A fill:#e1f5fe
    style A color:#0d47a1
    style B fill:#f3e5f5
    style B color:#6a1b9a
    style C fill:#e8f5e8
    style C color:#388e3c
    style D fill:#fff3e0
    style D color:#f57f17
    style E fill:#fce4ec
    style E color:#d81b60
    style F fill:#e0f2f1
    style F color:#004d40
    style G fill:#f1f8e9
    style G color:#33691e
    style H fill:#c8e6c9
    style H color:#1b5e20
    style I fill:#fff8e1
    style I color:#ff6f00
```

## ✅ What to Do and What to Avoid

### 👍 DO's

- 🗺️ **Come in with a plan** – decide high-level architecture and tech stack before engaging AI
- 👨‍💻 **Treat the AI as a junior dev** – review and direct its output
- 🔍 **Treat the AI as a researcher** – ask targeted questions to explore ideas and gather information
- 🏗️ **Use AI for scaffolding, boilerplate, and code review**
- 🔄 **Keep iterations small and test often**
- 📏 **Set coding standards and rules from the start**
- 🗃️ **Always use version control**
- 📚 **Maintain documentation close to code** (ADRs, PRDs, technical docs)
- 🧠 **Leverage AI for onboarding** – use LLMs for codebase analysis, explanations, and documentation

### 🚫 DON'Ts

- ⚠️ **Let the AI produce a whole codebase in one go** – avoid large, unreviewed code generations
- 🚫 **Skip human review** – always validate AI-generated code for correctness, security, and style
- ❌ **Neglect documentation** – keep docs updated and accessible for both humans and AI
- 🛑 **Ignore project-specific rules** – ensure AI tools are configured with your standards and context

### 🔒 Security and Compliance

- 🎯 **Remember: You own the code, not the AI** – you are fully responsible for quality, security, and functionality
- 🔒 **Never trust AI output blindly** – always review for security vulnerabilities, logic errors, and adherence to requirements
- 🧪 **Test AI-generated code thoroughly** – verify functionality, edge cases, and integration points
- 🛡️ **Run security scans** – use static analysis tools to catch potential vulnerabilities in AI-generated code
- 👥 **Get peer reviews** – have colleagues review AI-assisted code just as you would any other code

## 📚 External resources

- [🖱️ Cursor Rules Documentation](https://docs.cursor.com/context/rules)
- [🤖 GitHub Copilot Custom Instructions](https://docs.github.com/en/copilot/how-tos/custom-instructions)
- [🛠️ GitHub Copilot Customizations Repository](https://devblogs.microsoft.com/blog/introducing-awesome-github-copilot-customizations-repo)
- [📝 VS Code Copilot Customization](https://code.visualstudio.com/docs/copilot/copilot-customization)
