# go-atomicfile

Controlled atomic file publication for Go: explicit overwrite intent, destination-change detection, repeated checkpoints and Windows sharing-conflict errors.

```sh
go get github.com/marcuoli/go-atomicfile@v0.1.2
```

Module and build requirement: Go 1.27.5. Source compatibility: Go 1.26.0 tested on Windows with a lowered probe manifest and the same dependency graph. The golang.org/x/sys dependency sets this floor.

Functional import: `github.com/marcuoli/go-atomicfile/atomicfile`. Package name: `atomicfile`. Licensed under [UPL 1.0](LICENSE).

## Publish a file

```go
publication, err := atomicfile.NewPublication("settings.json", true)
if err != nil { return err }
f, err := publication.CreateTemp("settings-*.tmp")
if err != nil { return err }
defer os.Remove(f.Name())
if _, err := f.WriteString(`{"enabled":true}`); err != nil {
    f.Close()
    return err
}
if err := f.Sync(); err != nil { f.Close(); return err }
if err := f.Close(); err != nil { return err }
installed, err := publication.Commit(f.Name())
if err != nil { return fmt.Errorf("installed=%t: %w", installed, err) }
```

The snippet is a function body using `atomicfile`, `os` and `fmt`; see the runnable [consumer example](examples/configuration/main.go). `overwrite=false` refuses an existing destination and avoids overwriting a newly appeared file. Successive commits through one Publication preserve the initial overwrite decision and check previously published contents. A Commit error makes that Publication unusable; create a new one after reviewing the destination.

## Contracts and limits

- Use CreateTemp to stage on the destination filesystem. Write, sync when needed and close before Commit. Remove an unpublished temporary file yourself.
- Destination zero values fail closed. Publication methods reject a nil receiver. A Publication is serial and is not safe for concurrent operations.
- Errors preserve `errors.Is` classification: unsafe paths, existing/changed destinations, sharing conflicts and temporary-file creation/permission failures.
- Commit can report `installed=true` with an error if publication succeeded but later source cleanup failed. Do not assume an error means the destination was untouched.
- Inspection/content checks detect changes observed before replacement; they are not a lock or compare-and-swap transaction with concurrent writers. Serialize writers externally when required.
- Existing-file replacement uses native Windows replacement or rename on other platforms. New-file publication on non-Windows systems requires hard-link support. Cross-filesystem and unsupported-filesystem operations can fail.
- Atomic visibility depends on the underlying filesystem. The package does not promise power-loss durability, preserve the previous file's permissions/ACLs, or synchronize directory metadata. Temporary files request owner-only permissions subject to OS semantics.

Read [contribution and comment conventions](CONTRIBUTING.md), [architecture](docs/architecture.md) and [code management](docs/code-management.md).

## Directory layout

Implementation and focused tests live in atomicfile responsibility directories. Runnable consumers live in examples/<purpose>. Existing root imports remain available as thin compatibility aliases for the published v0.1.0 API. New code imports the functional packages.

Functional import: github.com/marcuoli/go-atomicfile/atomicfile. Run go run ./examples/configuration.
