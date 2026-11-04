// Package atomicfile provides controlled publication of regular files.
//
// Inspect and NewPublication capture overwrite intent before preparing a sibling
// temporary file. Commit detects observed destination changes and publishes using
// the platform replacement operation. Callers own writing, syncing and closing
// the temporary file and cleaning up any unpublished temporary path.
//
// Publication supports successive checkpoints and must be used serially.
// Inspection does not lock a path against other writers. Atomic visibility is
// subject to filesystem semantics and is not a crash-durability guarantee; callers
// requiring durable persistence or writer serialization must supply those policies.
package atomicfile
