# Monocle 🧐

Monocle is a powerful tool for managing monorepos, specifically designed to bridge the gap between GitLab CI/CD pipelines and monorepo management tools like **Nx**.

It allows you to dynamically generate GitLab CI configurations by resolving project sets (affected, unaffected, or all) directly within your `include` definitions.

## 🚀 Key Features

- **Project Discovery**: Automatically find projects based on their status (affected, unaffected, all) using Nx (Turbo strategy coming soon).
- **GitLab CI Compatibility**: Parses Ruby-style hashes passed from GitLab CI `inputs`.
- **Dynamic Placeholders**: Use the `@get(...)` syntax to inject project lists into your CI configuration.
- **Smart Filtering**: Filter by project type (e.g., `app`, `lib`) and use `omitempty` to keep your configurations clean.

## 🛠 Usage

### CLI Arguments

| Flag | Shorthand | Description |
|---|---|---|
| `--tool` | `-t` | Monorepo tool to use (currently supports `nx`). |
| `--include` | `-i` | The `include` array in Ruby-Hash format (usually passed from GitLab CI). |
| `--base` | | Base branch/commit for comparison (default: `main`). |
| `--head` | | Head branch/commit for comparison (default: `HEAD`). |
| `--cwd` | | Directory of the monorepo (default: `.`). |
| `--output`, `-o` | | File name for the generated YAML (default: `generated-pipeline.yml`). |
| `convert` | | **Subcommand**: Converts YAML from stdin into a Ruby Hash string. |

### GitLab CI Integration

Monocle is intended to be used within a generator template. It receives a list of templates to include and resolves any `@get(...)` placeholders before outputting the final YAML.

**Example `.gitlab-ci.yml`:**

```yaml
include:
  - local: templates/generator.yml
    inputs:
      tool: "nx" # or "turbo"
      include:
        - local: ci.yml
          inputs:
            affected_apps: '@get(status=affected,type=app,omitempty=true)'
            all_libs: '@get(status=all,type=lib)'
```

## 🔍 The `@get(...)` Syntax

Placeholders follow this format: `@get(status=..., type=..., omitempty=...)`

### Parameters

| Parameter | Options | Description |
|---|---|---|
| `status` | `affected`, `unaffected`, `all` | Which set of projects to retrieve. |
| `type` | e.g., `app`, `lib` | Optional filter for project type. |
| `omitempty`| `true`, `false` | If `true`, the key will be removed from the output if the project list is empty. |

**Example:**
`@get(status=affected, type=app, omitempty=true)` will resolve to a list of affected apps, or remove the field entirely if no apps are affected.

## 🔨 Development

### Build
```ps1
go build -o monocle.exe .
```

### Test
```ps1
go test ./...
```

## 📄 License
This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
