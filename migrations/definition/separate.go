package definition

import (
	"strconv"

	"github.com/progresshans/godj/migrations"
)

// The JSON scanner has already bounded depth and document bytes. Only the
// declared sides of a recognized composite contribute operation nodes.
func wireOperationCount(list jsonValue) int {
	count := len(list.array)
	for _, item := range list.array {
		kind, _ := item.member("kind")
		if kind.string == "separate_database_and_state" {
			for _, key := range []string{"database_operations", "state_operations"} {
				children, _ := item.member(key)
				count += wireOperationCount(children)
			}
		}
	}
	return count
}

func visitWireOperations(list jsonValue, path string, parent int, visit func(int, string, jsonValue)) {
	for i, item := range list.array {
		index := parent
		if index < 0 {
			index = i
		}
		pointer := path + "/" + strconv.Itoa(i)
		visit(index, pointer, item)
		kind, _ := item.member("kind")
		if kind.string == "separate_database_and_state" {
			for _, key := range []string{"database_operations", "state_operations"} {
				children, _ := item.member(key)
				visitWireOperations(children, pointer+"/"+key, index, visit)
			}
		}
	}
}

func appendCanonicalOperations(out []byte, operations []migrations.Operation) ([]byte, error) {
	out = append(out, '[')
	for i, operation := range operations {
		if i != 0 {
			out = append(out, ',')
		}
		var err error
		out, err = appendCanonicalOperation(out, operation)
		if err != nil {
			return nil, err
		}
	}
	return append(out, ']'), nil
}

func collectSeparateCandidates(value jsonValue, sourceID, pointer, app, name string, index int) []failureCandidate {
	object, valid, failures := semanticObjectCandidates(value, []string{"app_label", "database_operations", "kind", "state_operations"}, sourceID, pointer, app, name, index, CodeInvalidOperation)
	if !valid {
		return failures
	}
	label, _ := object.member("app_label")
	if label.kind != jsonString || label.string != app {
		failures = append(failures, semanticFailure(CodeInvalidOperation, sourceID, pointer+"/app_label", app, name, index, "invalid_operation"))
	}
	for _, key := range []string{"database_operations", "state_operations"} {
		list, _ := object.member(key)
		if list.kind != jsonArray || len(list.array) > MaxOperationsPerMigration {
			failures = append(failures, semanticFailure(CodeInvalidOperation, sourceID, pointer+"/"+key, app, name, index, "invalid_operation"))
			continue
		}
		for i, child := range list.array {
			failures = append(failures, collectOperationAt(child, sourceID, pointer+"/"+key+"/"+strconv.Itoa(i), app, name, index)...)
		}
	}
	return failures
}

func materializeSeparate(value jsonValue, app string) (migrations.Operation, bool) {
	op := migrations.SeparateDatabaseAndState{AppLabel: app}
	for _, part := range []struct {
		key     string
		members *[]migrations.Operation
	}{{"database_operations", &op.DatabaseOperations}, {"state_operations", &op.StateOperations}} {
		list, ok := value.member(part.key)
		if !ok || list.kind != jsonArray || len(list.array) > MaxOperationsPerMigration {
			return nil, false
		}
		members := make([]migrations.Operation, 0, len(list.array))
		for _, item := range list.array {
			member, ok := materializeOperation(item, app)
			if !ok {
				return nil, false
			}
			members = append(members, member)
		}
		*part.members = members
	}
	return op, op.Validate() == nil
}
