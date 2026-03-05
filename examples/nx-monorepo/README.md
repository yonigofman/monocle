# Nx Example Monorepo

This is a minimal Nx monorepo for testing **Monocle**.

## Structure
- `apps/app1`: Application
- `apps/app2`: Application
- `libs/lib1`: Library

## How to test with Monocle

From the root of the `monocle` project:

1. Build monocle:
   ```bash
   go build -o monocle.exe .
   ```

2. Generate a Ruby Hash for the include flag:
   ```bash
   $RUBY_HASH = echo '[{local: "ci.yml", inputs: {all_apps: "@get(status=all,type=app)"}}]' | .\monocle.exe convert
   ```

3. Run Monocle against this example:
   ```bash
   .\monocle.exe --tool nx --cwd examples/nx-monorepo --include $RUBY_HASH --verbose
   ```

Note: You need `node` and `npm` installed, and `npx nx` should be able to run.
