# 🤖 GitHub Copilot: Ask, Edit, and Agent Modes

GitHub Copilot offers three distinct modes that serve different purposes in your development workflow. Understanding when and how to use each mode can significantly improve your productivity and coding experience.

## 🗂️ Table of Contents

1. [🗂️ Overview of Copilot Modes](#🗂️-overview-of-copilot-modes)
2. [❓ Ask Mode: The Quick Gut Check](#❓-ask-mode-the-quick-gut-check)
   - [🔍 What it does](#🔍-what-it-does)
   - [✨ Key features](#✨-key-features)
   - [⏰ When to use Ask Mode](#⏰-when-to-use-ask-mode)
   - [💡 Example scenarios](#💡-example-scenarios)
3. [✏️ Edit Mode: You're Still in Charge, Just Moving Faster](#✏️-edit-mode-youre-still-in-charge-just-moving-faster)
   - [⚙️ How it works](#⚙️-how-it-works)
   - [🛠️ Key capabilities](#🛠️-key-capabilities)
   - [⏰ When to use Edit Mode](#⏰-when-to-use-edit-mode)
   - [💡 Example workflow](#💡-example-workflow)
   - [✅ Best practices for Edit Mode](#✅-best-practices-for-edit-mode)
4. [🦾 Agent Mode: A Lot of Power, When You're Ready for It](#🦾-agent-mode-a-lot-of-power-when-youre-ready-for-it)
   - [⚙️ How it operates](#⚙️-how-it-operates)
   - [🛠️ Key capabilities](#🛠️-key-capabilities-1)
   - [⏰ When to use Agent Mode](#⏰-when-to-use-agent-mode)
   - [⚠️ Agent Mode considerations](#⚠️-agent-mode-considerations)
   - [🧭 Working effectively with Agent Mode](#🧭-working-effectively-with-agent-mode)
5. [📝 Instructions and Prompts](#📝-instructions-and-prompts)
   - [⚙️ Custom Instructions](#⚙️-custom-instructions)
   - [📄 Prompt Files (Experimental)](#📄-prompt-files-experimental)
6. [🔎 Select and Quick Fix](#🔎-select-and-quick-fix)
   - [🖱️ Using Select with Copilot](#🖱️-using-select-with-copilot)
   - [⚡ Quick Fix Integration](#⚡-quick-fix-integration)
   - [⌨️ Keyboard Shortcuts](#⌨️-keyboard-shortcuts)
7. [📋 Best Practices and Guidelines](#📋-best-practices-and-guidelines)
   - [🧭 Choosing the Right Mode](#🧭-choosing-the-right-mode)
   - [🔒 Security and Safety Considerations](#🔒-security-and-safety-considerations)
   - [🚀 Improving Copilot Performance](#🚀-improving-copilot-performance)
   - [⚠️ Common Pitfalls to Avoid](#⚠️-common-pitfalls-to-avoid)
8. [🏁 Conclusion](#🏁-conclusion)
9. [🌐 External Resources](#🌐-external-resources)

## 🗂️ Overview of Copilot Modes

GitHub Copilot provides three different interaction modes in VS Code:

1. ❓ **Ask Mode** - Quick questions and explanations
2. ✏️ **Edit Mode** - Targeted code modifications with your approval
3. 🦾 **Agent Mode** - Autonomous multi-step tasks across your project

Each mode offers different levels of control and automation, allowing you to choose the right tool for the specific task at hand.

## ❓ Ask Mode: The Quick Gut Check

### 🔍 What it does

Ask mode is the simplest and most straightforward way to interact with GitHub Copilot. It's designed for getting quick answers and explanations without making any changes to your code.

### ✨ Key features

- 🛡️ **Non-invasive**: Never touches your code
- 🧠 **Context-aware**: Uses your current editor environment for context
- ⚡ **Fast responses**: Immediate answers to programming questions
- 🚫 **No commitment**: No project changes or architectural decisions

### ⏰ When to use Ask Mode

- 🧐 **Code explanation**: "What does this function do?"
- 📚 **Quick reference**: "How do I use async/await in JavaScript?"
- 🏆 **Best practices**: "What's the most efficient sorting algorithm for this dataset?"
- 🎨 **Framework help**: "How do I style this with Tailwind CSS?"
- 🐞 **Debugging insight**: "Why might this code be throwing an error?"
- 📖 **Learning**: "Explain closures in JavaScript"

### 💡 Example scenarios

```text
// Highlight some code and ask:
"How can I test this function?"
"What edge cases should I consider?"
"Is there a more efficient way to write this?"
"How does this algorithm work?"
```

## ✏️ Edit Mode: You're Still in Charge, Just Moving Faster

### ⚙️ How it works

Edit mode allows you to describe changes in natural language, and Copilot will apply inline, review-ready code edits across selected files. Crucially, it shows you the diff before applying any changes.

### 🛠️ Key capabilities

- 🎯 **Surgical precision**: Makes only the changes you specify
- 📝 **Diff preview**: Shows exactly what will change before applying
- 📂 **Multi-file support**: Can edit multiple files simultaneously
- 👍 **Your approval required**: Nothing saves without your explicit consent
- 🛠️ **Custom instructions support**: Can follow your team's coding standards

### ⏰ When to use Edit Mode

- 🔄 **Refactoring**: "Convert this to use async/await"
- ➕ **Adding features**: "Add error handling to this function"
- 🧹 **Code cleanup**: "Remove unused variables and optimize this code"
- 🖊️ **Style changes**: "Convert this to use arrow functions"
- 🐛 **Bug fixes**: "Fix the null pointer exception in this method"
- 📄 **Adding documentation**: "Add JSDoc comments to these functions"

### 💡 Example workflow

1. 🖱️ Select the code you want to modify
2. 💬 Type your instruction: "add error handling and logging"
3. 👀 Review the proposed changes in the diff
4. ✅ Accept or reject the changes

### ✅ Best practices for Edit Mode

- 📝 Be specific in your instructions
- 🎯 Select the exact code you want modified
- 👀 Always review the diff before accepting
- 🛠️ Use custom instructions to maintain consistency
- 🔬 Start with small, focused changes

## 🦾 Agent Mode: A Lot of Power, When You're Ready for It

### ⚙️ How it operates

Agent mode is the most powerful and autonomous mode. It can plan multi-step tasks, select files, run commands, and iterate on code changes until the task is complete.

### 🛠️ Key capabilities

- 🤖 **Autonomous operation**: Plans and executes multi-step tasks
- 🌍 **Project-wide awareness**: Can reason across your entire codebase
- 🧰 **Tool integration**: Can run terminal commands and use various tools
- ⚡ **Automatic application**: Applies changes without stopping for permission
- 🧠 **Context retention**: Maintains significant context across the session

### ⏰ When to use Agent Mode

- 🏗️ **Feature development**: "Build a user authentication system"
- 🏭 **Project scaffolding**: "Create a REST API with Express and TypeScript"
- 🔄 **Complex refactoring**: "Restructure this project to use dependency injection"
- 🐞 **Bug investigation**: "Find and fix all memory leaks in this application"
- 📄 **Documentation**: "Generate comprehensive API documentation"
- 🧪 **Testing**: "Add unit tests for all components in the src folder"

### ⚠️ Agent Mode considerations

- 🤖 **More autonomous**: Makes decisions and applies changes automatically
- 🤝 **Requires trust**: You're giving up some direct control
- 🎯 **Best with clear goals**: Works better with well-defined, high-level tasks
- 🛠️ **Needs good instructions**: Benefits greatly from custom instructions
- 👀 **Review important**: Always review the changes, especially for critical code

### 🧭 Working effectively with Agent Mode

1. 🎯 **Set clear expectations**: Provide detailed, specific goals
2. 🛠️ **Use custom instructions**: Define your coding standards and preferences
3. 👀 **Monitor progress**: Stay engaged and provide feedback
4. 🧭 **Be ready to guide**: Nudge the agent back on track if needed
5. ✅ **Review thoroughly**: Always examine the final output

## 📝 Instructions and Prompts

### ⚙️ Custom Instructions

Custom instructions help Copilot understand your coding style, preferences, and project requirements. They're automatically included in every chat request.

#### Types of Custom Instructions

1. 📁 **`.github/copilot-instructions.md`** - Repository-wide instructions
2. 📝 **`.instructions.md` files** - Task-specific instructions with glob patterns
3. ⚙️ **VS Code settings** - Instructions for specific scenarios (code generation, tests, commits, etc.)

#### Setting up Custom Instructions

**Repository Instructions (`/github/copilot-instructions.md`):**

```markdown
# Project Coding Standards

## TypeScript Guidelines
- Use strict TypeScript configuration
- Prefer interfaces over types for object shapes
- Use descriptive variable names
- Add JSDoc comments for public APIs

## React Patterns
- Use functional components with hooks
- Implement proper error boundaries
- Follow single responsibility principle
- Use TypeScript for all prop definitions

## Testing Requirements
- Write unit tests for all business logic
- Use Jest and React Testing Library
- Aim for >80% code coverage
- Include integration tests for API endpoints
```

**Task-specific Instructions (`.instructions.md`):**

```markdown
---
applyTo: "**/*.test.ts"
description: "Testing guidelines for TypeScript files"
---

# Testing Instructions

- Use descriptive test names that explain the scenario
- Follow AAA pattern (Arrange, Act, Assert)
- Mock external dependencies
- Test both success and error cases
```

**VS Code Settings:**

```json
{
  "github.copilot.chat.codeGeneration.instructions": [
    {
      "text": "Always add TypeScript types for function parameters and return values."
    },
    {
      "text": "Use const assertions for literal object types."
    },
    {
      "file": "coding-standards.instructions.md"
    }
  ]
}
```

### 📄 Prompt Files (Experimental)

Prompt files are reusable prompts for common tasks, stored as `.prompt.md` files.

#### Example Prompt File

```markdown
---
mode: "agent"
description: "Generate a complete React component with TypeScript"
---

# Create React Component

Create a new React component with the following requirements:

## Component Specifications
- Use TypeScript with proper prop types
- Include comprehensive JSDoc documentation
- Implement proper error handling
- Add unit tests using Jest and React Testing Library
- Follow the project's styling guidelines

## File Structure
- Component file: `${input:componentName}.tsx`
- Test file: `${input:componentName}.test.tsx`
- Styles file: `${input:componentName}.module.css`

## Additional Context
Reference these files for patterns:
- [Base Component](../components/BaseComponent.tsx)
- [Testing Utils](../utils/testUtils.ts)

The component should be named: ${input:componentName:Enter component name}
```

## 🔎 Select and Quick Fix

### 🖱️ Using Select with Copilot

The select functionality allows you to highlight specific code for Copilot to analyze or modify:

1. **Highlight code** you want to work with
2. **Right-click** and choose Copilot options
3. **Use chat** with the selected context
4. **Apply suggestions** directly to the selection

### ⚡ Quick Fix Integration

Copilot integrates with VS Code's Quick Fix feature:

1. **Hover over errors** or warnings in your code
2. **Press `Ctrl+.` (Cmd+.)** to open Quick Fix menu
3. **Select Copilot suggestions** from the menu
4. **Apply fixes** with one click

#### Common Quick Fix scenarios

- 🛠️ Fix TypeScript errors
- ➕ Add missing imports
- 🧩 Implement interface methods
- 🔄 Convert between async/sync patterns
- 🛡️ Add error handling
- 🚀 Optimize performance issues

### ⌨️ Keyboard Shortcuts

- 💬 **Open Copilot Chat**: `Ctrl+Shift+I` (Windows/Linux) or `Cmd+Shift+I` (Mac)
- 💬 **Inline Chat**: `Ctrl+I` (Windows/Linux) or `Cmd+I` (Mac)
- ⚡ **Quick Fix**: `Ctrl+.` (Windows/Linux) or `Cmd+.` (Mac)
- ✅ **Accept Suggestion**: `Tab`
- ❌ **Reject Suggestion**: `Esc`

## 📋 Best Practices and Guidelines

### 🧭 Choosing the Right Mode

| Scenario | Recommended Mode | Why |
|----------|------------------|-----|
| ⚡ Quick question about code | Ask | Non-invasive, fast answers |
| ✏️ Small, focused code changes | Edit | Precise control with preview |
| 🏗️ Building new features | Agent | Handles complexity and multiple files |
| 📖 Learning new concepts | Ask | Educational, no code changes |
| 🔄 Refactoring existing code | Edit | Careful, reviewed changes |
| 🏭 Project setup/scaffolding | Agent | Can handle multiple files and setup |

### 🔒 Security and Safety Considerations

1. 👀 **Always review changes** before accepting them
2. ⚠️ **Be cautious with sensitive code** (credentials, security logic)
3. 🧪 **Test thoroughly** after applying AI-generated changes
4. 🗂️ **Use version control** to track all modifications
5. 📦 **Verify dependencies** that are added or modified

### 🚀 Improving Copilot Performance

1. 🧩 **Provide context** through file selections and clear descriptions
2. 🏷️ **Use descriptive names** for variables, functions, and files
3. 📝 **Write good comments** and documentation
4. ⚙️ **Set up custom instructions** for your project
5. 🎯 **Be specific** in your requests and prompts
6. 🔁 **Iterate and refine** your instructions based on results

### ⚠️ Common Pitfalls to Avoid

- 🦾 **Over-relying on Agent mode** for simple tasks
- 👀 **Not reviewing generated code** thoroughly
- ⚙️ **Ignoring custom instructions** setup
- 🗣️ **Being too vague** in prompts and requests
- 🧪 **Not testing AI-generated code** properly
- 🚨 **Applying changes to critical systems** without careful review

## 🏁 Conclusion

GitHub Copilot's three modes offer different levels of assistance and automation. Start with Ask mode for learning and quick questions, use Edit mode for precise modifications, and leverage Agent mode for complex, multi-step tasks. Always combine AI assistance with your expertise, thorough review, and proper testing practices.

Remember: AI is a powerful tool that amplifies your capabilities, but your judgment, experience, and oversight remain essential for producing high-quality, secure, and maintainable code.

## 🌐 External Resources

- [Official YT VSCode Channel](https://www.youtube.com/@code)
