---
name: exenv
description: Use when generating or updating .env files from templates, running the exenv CLI, or authoring .env.example files with type and secret annotations.
---

# Using exenv

`exenv` converts example templates (`.env.example`, `.env.sample`, `.env.template`) into working `.env` files with comment guidance, validation, shell environment inheritance, and merge safety.

## 1. Running the CLI

### Interactive Setup
Run `exenv` in any directory containing a template file:

```bash
exenv
```

- Discovers templates breadth-first (up to 5 levels deep) and respects `.gitignore`.
- Prompts variable-by-variable, partitioned by section comment headers.
- Pre-fills values already defined in an existing `.env` or exported in your shell session.
- Displays an interactive summary card before confirming the write.

### Explicit Paths
```bash
# Positional syntax
exenv .env.example .env.local

# Flag syntax
exenv --source config/.env.template --out config/.env
```

### Non-Interactive & CI Automation
```bash
# Accept defaults; exits with error if a @required key lacks a default
exenv --defaults

# Preview generated output to stdout without modifying disk
exenv --defaults --dry-run
```

### Key Flags Reference
- `-d, --defaults`: Non-interactive mode using default and shell values.
- `-f, --force`: Ignore existing `.env` values and reset to template defaults.
- `-y, --yes`: Skip final review confirmation card.
- `--no-env`: Disable inheriting environment variables from active shell session.
- `--no-ignore`: Ignore `.gitignore` rules during directory scanning.
- `--no-backup`: Skip creating `.env.bak` when overwriting an existing file.
- `--show-secrets`: Display secret values in plain text.

---

## 2. Authoring `.env.example` Templates

Structure templates so `exenv` generates intuitive interactive forms and clear descriptions.

### Section Grouping
Use header comment lines with delimiters (`---`, `===`, `###`) to group variables into multi-page form sections:

```bash
# --- Server Settings ---
PORT=8080
HOST=localhost

# --- Database Configuration ---
DB_HOST=127.0.0.1
DB_PORT=5432
```

### Variable Doc Comments
Comments immediately preceding a variable definition are displayed as field descriptions during prompting:

```bash
# The public base URL used for webhook callbacks
PUBLIC_APP_URL="http://localhost:3000"
```

### Supported Annotations

Place annotations in the doc comments preceding the variable:

| Annotation | Effect | Example |
| :--- | :--- | :--- |
| `@secret` | Forces password input masking in prompts and summary cards | `# @secret` |
| `@public` | Overrides secret masking for sensitive key names | `# @public` |
| `@required` | Requires non-empty input; fails `--defaults` if unset | `# @required` |
| `@options <a,b,c>` | Renders an interactive select dropdown | `# @options dev,staging,prod` |
| `@bool` | Renders a boolean selector (true/false) | `# @bool Enable metrics` |

### Annotated Template Example

```bash
# --- Application Environment ---
# Deployment target environment
# @options dev,staging,prod
# @required
APP_ENV=dev

# Server listening port
PORT=8080

# --- Authentication & Secrets ---
# JWT signing secret key
# @secret
# @required
JWT_SECRET=

# Public encryption key
# @public
PUBLIC_ENCRYPTION_KEY=""

# --- Feature Flags ---
# Enable experimental background workers
# @bool
ENABLE_WORKERS=false
```
