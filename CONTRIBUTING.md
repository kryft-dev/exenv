# Contributing to exenv

Thank you for your interest in contributing to exenv.

## Development Requirements

- Go 1.22 or higher
- Git

## Getting Started

1. Fork the repository on GitHub.
2. Clone your fork locally:
   ```bash
   git clone https://github.com/<your-username>/exenv.git
   cd exenv
   ```
3. Run tests to verify setup:
   ```bash
   go test -race ./...
   ```

## Code & Skill Guidelines

- Keep code modular and concise. No single file should exceed 200 lines.
- Write unit tests for new features and bug fixes.
- Run tests with race detection: `go test -race ./...`
- Format code with `gofmt -s -w .`
- Check code quality with `go vet ./...`
- If your change introduces or modifies CLI flags, template annotations, or runtime behaviors, update the agent skill documentation in `skills/exenv/SKILL.md`.
## Commit Style

Use Conventional Commits format:

```text
feat(parser): add support for custom enum tags
fix(discovery): resolve symlink loop in deep directory traversal
test(ast): add edge case tests for multiline double quotes
docs: update flag reference table in README
```

## Pull Request Process

1. Create a focused feature branch from `main`.
2. Ensure all tests pass and no linter warnings are introduced.
3. Update `README.md` and `skills/exenv/SKILL.md` if CLI behavior or annotations changed.
4. Open a Pull Request with a clear description of the changes and motivation.
