# Issue #112 Resolution: mountfs.go chown errors

## Problem
When building with `egg build -o kernel.sh` on Ubuntu with Go 1.16.15, the following compilation errors occurred:

```
../../go/pkg/mod/github.com/icexin/eggos@v0.4.1/fs/mount/mountfs.go:262:30: cannot use m (type *MountableFs) as type afero.Fs in argument to lstatIfPossible:
	*MountableFs does not implement afero.Fs (missing Chown method)
../../go/pkg/mod/github.com/icexin/eggos@v0.4.1/fs/mount/mountfs.go:266:18: cannot use m (type *MountableFs) as type afero.Fs in argument to departWalk:
	*MountableFs does not implement afero.Fs (missing Chown method)
```

## Root Cause
The `afero` library was updated from v1.4.0 to v1.8.1, which added a new `Chown` method to the `afero.Fs` interface. The `MountableFs` type did not implement this method, causing it to no longer satisfy the interface.

## Solution
**Status: ✅ FIXED**

The issue was resolved in commit `4892e84bae9887248168f7f498d9aedf4a3bdb51` (PR #103) on February 10, 2022.

### Implementation
Added the `Chown` method to `fs/mount/mountfs.go`:

```go
// Chown changes the uid and gid of the named file.
func (m *MountableFs) Chown(name string, uid, gid int) error {
	fs, _, rel := m.node.findPath(name)
	return wrapErrorPath(name, fs.Chown(rel, uid, gid))
}
```

### How It Works
1. **Path Resolution**: Uses `m.node.findPath(name)` to find the appropriate mounted filesystem for the given path
2. **Delegation**: Delegates the `Chown` operation to the underlying filesystem with the relative path
3. **Error Handling**: Wraps any errors with the original path using `wrapErrorPath` for better error messages

### Related Changes
The same commit also added `Chown` implementations to other filesystem types:
- `fs/logger/logger.go` - Logs the chown operation and delegates to underlying fs
- `fs/stripprefix/stripprefix.go` - Strips prefix and delegates to underlying fs
- `fs/chdir/chdir.go` - Adjusts path and delegates to underlying fs
- `fs/smb/fs.go` - Stub implementation (returns nil)

## Verification
The fix can be verified by:

1. **Interface Assertion**: Line 29 of `fs/mount/mountfs.go` contains:
   ```go
   var _ Fs = (*MountableFs)(nil)
   ```
   This compile-time assertion ensures `MountableFs` implements `afero.Fs`.

2. **Method Presence**: The `Chown` method is present at lines 321-325.

3. **Compilation**: The code compiles without errors related to missing `Chown` method.

## For Users Experiencing This Issue
If you're still experiencing this error:

1. **Update your code**: Pull the latest changes from the repository
2. **Update dependencies**: Run `go mod tidy` to ensure you have the correct versions
3. **Verify version**: Ensure you're using eggos v0.4.2 or later (the fix was included after v0.4.1)

## Technical Details
- **Affected Version**: v0.4.1 and earlier
- **Fixed In**: Commit 4892e84 (included in versions after v0.4.1)
- **Related PR**: #103
- **Afero Version**: v1.8.1
- **Go Version Compatibility**: Go 1.16+
