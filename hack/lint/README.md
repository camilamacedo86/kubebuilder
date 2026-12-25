# Kubebuilder lint rules

Run `make lint` to check the main Go module. It runs golangci-lint and the
project rules. CI runs the project rules through `make verify-lint`.

| Command | What it checks |
| --- | --- |
| `make lint-project-rules` | All project rules, with and without the `integration` build tag |
| `make lint-fix` | Applies golangci-lint fixes, then checks the project rules |
| `go test ./hack/lint/...` | The rules themselves, using example Go programs |

The project rules run through `go vet`. Running golangci-lint alone skips them.

## Tests that use the Kubebuilder binary

These four checks apply to `*_test.go` files. Use the [test context](../../test/e2e/utils/test_context.go)
so each test runs the same binary in its own project directory.

Run `make install` and check that `command -v kubebuilder` points to the binary
you just installed. In a Ginkgo spec, create the test context once and reuse it.

```go
kbc, err := utils.NewTestContext(util.KubebuilderBinName, "GO111MODULE=on")
Expect(err).NotTo(HaveOccurred())
DeferCleanup(kbc.Destroy)
Expect(kbc.Prepare()).To(Succeed())
```

### Building Kubebuilder · `testBuildsKubebuilder`

A test that builds its own copy can run a different binary from the one you
installed. The rule checks the targets of `go build`, `go install`, `go run`,
and `gexec.Build`. You can still build a helper by specifying its package.

```go
// Reported in a test under pkg/sub.
exec.Command("go", "build", "-C", "../..", ".")

// Allowed. The package path identifies the helper.
exec.Command("go", "build", "-o", "kubebuilder", "./testdata/helper")
```

The check resolves string constants and relative `-C` paths from the test
package. Without `-C`, it treats paths such as `../..` as the Kubebuilder
checkout. For `go run`, it checks one package or the leading list of Go
files and ignores arguments passed to the program.

### Looking up the binary · `testFindsKubebuilder`

Use the binary name from the test context. A separate `exec.LookPath` lookup
bypasses the name configured for the test.

```go
// Reported
binary, err := exec.LookPath("kubebuilder")

// Allowed
binary := kbc.BinaryName
```

### Choosing the command name · `testRunsKubebuilderByName`

Use `kbc.BinaryName` or `util.KubebuilderBinName` when you construct a command
with `exec.Command` or `exec.CommandContext`. This keeps the command name
consistent with the test setup.

```go
// Reported
cmd := exec.Command("kubebuilder", "version")

// Allowed
cmd := exec.Command(kbc.BinaryName, "version")
```

### Running the command · `testRunsKubebuilderDirectly`

Calling `Run`, `Start`, `Output`, or `CombinedOutput` directly on a new command
skips the test context's working directory and environment. Use a method such
as `kbc.Init` when available. For other commands, use `kbc.Run`.

```go
// Reported
output, err := exec.Command(util.KubebuilderBinName, "version").CombinedOutput()

// Allowed
output, err := kbc.Run(exec.Command(kbc.BinaryName, "version"))
```

The analyzer checks calls where you construct the command. It cannot follow
later changes to `cmd.Dir` or a separate `cmd.Run()` call.

## Add a project rule

1. For a test context check, extend [the existing analyzer](test_context.go).
   For an independent check, define a Go analyzer in its own file and register
   it with `unitchecker.Main` in [main.go](main.go).
2. Add reported and allowed cases to a test. See [the test context examples](test_context_test.go).
3. Document the diagnostic name, the reason for the check, and both examples here.
4. Run `go test ./hack/lint/...` and `make lint`.
