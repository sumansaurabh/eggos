# Fix for GitHub Issue #109: Build Error in Helloworld Example

## Problem

When running `egg run` or `egg build` commands, users encountered the following error:

```
package github.com/icexin/eggos/app/examples/helloworld
        imports github.com/icexin/eggos
        imports github.com/icexin/eggos/drivers/e1000
        imports github.com/icexin/eggos/inet
        imports gvisor.dev/gvisor/pkg/abi/linux
        imports gvisor.dev/gvisor/pkg/gohacks: build constraints exclude all Go files in /root/go/pkg/mod/gvisor.dev/gvisor@v0.0.0-20210716193733-566c23a60eea/pkg/gohacks
```

## Root Cause

The issue was caused by the `gvisor.dev/gvisor` dependency version `v0.0.0-20210716193733-566c23a60eea`. This version has build constraints in the `pkg/gohacks` package that are incompatible with the Go module system when using the `gvisor.dev/gvisor` import path directly.

The `gohacks` package contains platform-specific code with build tags that were not being satisfied when the module was imported via the `gvisor.dev` vanity import path.

## Solution

The fix involves adding a `replace` directive in `go.mod` to use the GitHub repository directly instead of the vanity import path:

```go
replace gvisor.dev/gvisor => github.com/google/gvisor v0.0.0-20210716193733-566c23a60eea
```

This replace directive tells Go to fetch the gvisor module from `github.com/google/gvisor` instead of `gvisor.dev/gvisor`, which resolves the build constraint issues.

## Changes Made

### go.mod

Added the following replace directive at the end of the file:

```go
replace gvisor.dev/gvisor => github.com/google/gvisor v0.0.0-20210716193733-566c23a60eea
```

### go.sum

Updated automatically by running `go mod tidy` to include the new dependency checksums for `github.com/google/gvisor`.

## Verification

After applying the fix, the helloworld example builds successfully:

```bash
$ cd app/examples/helloworld
$ go build -v
# Build succeeds without errors
```

## Usage

Users can now run the helloworld example without errors:

```bash
$ egg run app/examples/helloworld
# or
$ egg build -o kernel.elf app/examples/helloworld
```

## Technical Details

The `replace` directive is a standard Go modules feature that allows you to:
1. Use a different import path for a module
2. Use a local copy of a module
3. Use a fork of a module

In this case, we're using it to work around the vanity import path issue with gvisor, ensuring that the module is fetched from the correct source where the build constraints are properly satisfied.

## Compatibility

- **Go Version**: This fix is compatible with Go 1.16.x as required by the project
- **Existing Code**: No changes to existing application code are required
- **Dependencies**: All other dependencies remain unchanged

## Alternative Solutions Considered

1. **Downgrading gvisor version**: Attempted but older versions were not available or had other compatibility issues
2. **Using build tags**: Would require modifying build commands and scripts throughout the project
3. **Forking gvisor**: Unnecessary complexity when a simple replace directive solves the issue

## References

- [Go Modules Replace Directive Documentation](https://go.dev/ref/mod#go-mod-file-replace)
- [gvisor GitHub Repository](https://github.com/google/gvisor)
- [Issue #109](https://github.com/icexin/eggos/issues/109)
