package execution

import "go/types"

// A read of a BeforeEach field with an established overwrite window. These
// facts let each rule decide applicability and diagnostic precedence explicitly.
type sharedFieldRead struct {
	Event             parallelEvent
	StoresContext     bool
	AlsoReadInCleanup bool
}

func findSharedFieldReads(paths []parallelPath) []sharedFieldRead {
	// BeforeEach supplies the write independently of an unsupported sibling
	// body. Receiver access in unknown code could restore/replace that field;
	// never interpret those effects as either an observed write or a safe body.
	for _, path := range paths {
		if path.Executions == noExecutions {
			continue
		}
		if !path.beforeEach.understood || !path.afterEach.understood ||
			(!path.test.understood && path.test.unknownReceiverAccess) {
			return nil
		}
	}
	replaced := fieldsWrittenOutsideBeforeEach(paths)
	var reads []sharedFieldRead
	for i, path := range paths {
		if path.understood && path.parallel && path.Executions > 0 && hasLaterExecution(paths, i) {
			reads = append(reads, sharedReadsInPath(path, replaced)...)
		}
	}
	return reads
}

// A suspended consumer allows every later scheduled execution to enter
// BeforeEach, regardless of whether that sibling itself calls Parallel.
func hasLaterExecution(paths []parallelPath, index int) bool {
	if paths[index].Executions >= 2 {
		return true
	}
	for _, later := range paths[index+1:] {
		if later.Executions > 0 {
			return true
		}
	}
	return false
}

// Additional writes require ordering analysis beyond the BeforeEach model.
func fieldsWrittenOutsideBeforeEach(paths []parallelPath) map[*types.Var]bool {
	fields := make(map[*types.Var]bool)
	for _, path := range paths {
		if path.Executions == noExecutions {
			continue
		}
		// These facts remain relevant even when an earlier lifecycle stage is
		// unknown and consequently absent from the reachable prefix.
		for _, body := range []parallelBody{path.test, path.afterEach} {
			for _, event := range body.events {
				if event.Kind == parallelFieldWrite {
					fields[event.Field] = true
				}
			}
		}
	}
	return fields
}

func cleanupFields(events []parallelEvent) map[*types.Var]bool {
	fields := make(map[*types.Var]bool)
	for _, event := range events {
		if event.InCleanup {
			fields[event.Field] = true
		}
	}
	return fields
}

func sharedReadsInPath(path parallelPath, replaced map[*types.Var]bool) []sharedFieldRead {
	cleanup := cleanupFields(path.Events)
	writes := make(map[*types.Var]parallelEvent)
	var reads []sharedFieldRead
	suspended := false
	for _, event := range path.Events {
		switch event.Kind {
		case ParallelCall:
			suspended = true
		case parallelFieldWrite:
			delete(writes, event.Field)
			if event.beforeEach && !suspended {
				writes[event.Field] = event
			}
		case parallelFieldRead:
			write, ok := writes[event.Field]
			if !ok || replaced[event.Field] || (!suspended && !event.InCleanup) {
				continue
			}
			reads = append(reads, sharedFieldRead{
				Event:             event,
				StoresContext:     write.StoresContext,
				AlsoReadInCleanup: cleanup[event.Field],
			})
		}
	}
	return reads
}
