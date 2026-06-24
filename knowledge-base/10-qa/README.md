# 🧪 QA & AI-Powered Testing Tools

Quality assurance is essential in AI-augmented development. This page provides recommendations for modern QA tools that integrate AI capabilities to automate test generation, maintenance, and debugging.

## 📋 Table of Contents

- [🎭 Playwright Test Agents](#🎭-playwright-test-agents)
- [🔗 Resources](#🔗-resources)

---

## 🎭 Playwright Test Agents

**AI-powered test automation with three specialized agents**

Playwright now includes built-in AI agents that work together to create and maintain comprehensive test coverage automatically.

### **Key Features**
- **🎭 Planner Agent**: Explores your app and generates human-readable test plans
- **🎭 Generator Agent**: Transforms test plans into executable Playwright tests
- **🎭 Healer Agent**: Automatically fixes failing tests when UI changes occur

### **Setup**

Initialize agents for your preferred AI platform:

```bash
# VS Code (GitHub Copilot) - requires VS Code v1.105+
npx playwright init-agents --loop=vscode

# Claude Code (Anthropic)
npx playwright init-agents --loop=claude

# OpenAI / OpenCode
npx playwright init-agents --loop=opencode
```

### **Debugging**

Chrome DevTools integration for enhanced debugging:

```bash
# Run with inspector
npx playwright test --headed --debug

# Record and view traces
npx playwright test --trace on
npx playwright show-trace trace.zip
```

### **Best For**
- End-to-end testing automation
- Self-healing test suites
- Reducing test maintenance overhead
- Teams using VS Code, Claude, or OpenAI

### **Learn More**
- [Official Documentation](https://playwright.dev/docs/test-agents)
- [Debugging Guide](https://playwright.dev/docs/debug)
- [Best Practices](https://playwright.dev/docs/best-practices)

---

## 🔗 Resources

### General QA Resources
- [Playwright Official Docs](https://playwright.dev/)
- [Chrome DevTools Protocol](https://chromedevtools.github.io/devtools-protocol/)

### Best Practices
- Start with a solid seed test that defines patterns for generated tests
- Use agents sequentially: Planner → Generator → Healer
- Always review and audit AI-generated tests
- Keep agent definitions updated with Playwright releases
- Vet test plans before generation to avoid testing malicious scenarios

---

## 📝 Contributing

Have a QA tool recommendation? This page is actively maintained and updated with the latest AI-powered testing tools. Feel free to suggest additions.
