package definition

import (
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/schema/ir"
)

func appendCanonicalRunSQL(out []byte, op migrations.RunSQL) ([]byte, error) {
	out, err := appendCanonicalString(append(out, `{"app_label":`...), op.AppLabel)
	if err != nil {
		return nil, err
	}
	out, err = appendSQLStatements(append(out, `,"forward":`...), op.Forward)
	if err != nil {
		return nil, err
	}
	out, err = appendSQLStatements(append(out, `,"kind":"run_sql","reverse":`...), op.Reverse)
	return append(out, '}'), err
}

func appendSQLStatements(out []byte, statements []migrations.SQLStatement) ([]byte, error) {
	if statements == nil {
		return append(out, "null"...), nil
	}
	out = append(out, '[')
	for i, s := range statements {
		if i != 0 {
			out = append(out, ',')
		}
		out = append(out, `{"params":[`...)
		for j, p := range s.Params {
			if j != 0 {
				out = append(out, ',')
			}
			if p == nil {
				out = append(out, "null"...)
				continue
			}
			var err error
			out, err = appendCanonicalScalar(out, *p)
			if err != nil {
				return nil, err
			}
		}
		var err error
		out, err = appendCanonicalString(append(out, `],"sql":`...), s.SQL)
		if err != nil {
			return nil, err
		}
		out = append(out, '}')
	}
	return append(out, ']'), nil
}

func collectRunSQLCandidates(v jsonValue, sourceID, pointer, app, name string, index int) []failureCandidate {
	obj, valid, failures := semanticObjectCandidates(v, []string{"app_label", "forward", "kind", "reverse"}, sourceID, pointer, app, name, index, CodeInvalidOperation)
	if !valid {
		return failures
	}
	if _, ok := materializeRunSQL(obj, app); !ok {
		failures = append(failures, semanticFailure(CodeInvalidOperation, sourceID, pointer, app, name, index, "invalid_operation"))
	}
	return failures
}

func materializeRunSQL(v jsonValue, app string) (migrations.Operation, bool) {
	label, _ := v.member("app_label")
	f, _ := v.member("forward")
	r, _ := v.member("reverse")
	forward, ok := materializeSQLStatements(f)
	if !ok || label.kind != jsonString || label.string != app {
		return nil, false
	}
	reverse, ok := materializeSQLStatements(r)
	op := migrations.RunSQL{AppLabel: app, Forward: forward, Reverse: reverse}
	return op, ok && op.Validate() == nil
}

func materializeSQLStatements(v jsonValue) ([]migrations.SQLStatement, bool) {
	if v.kind == jsonNull {
		return nil, true
	}
	if v.kind != jsonArray || len(v.array) > migrationsql.MaxItems {
		return nil, false
	}
	list := make([]migrations.SQLStatement, len(v.array))
	for i, item := range v.array {
		text, _ := item.member("sql")
		params, _ := item.member("params")
		if item.kind != jsonObject || len(item.object) != 2 || text.kind != jsonString || params.kind != jsonArray || len(params.array) > migrationsql.MaxItems {
			return nil, false
		}
		s := migrations.SQLStatement{SQL: text.string}
		if len(params.array) > 0 {
			s.Params = make([]*ir.Scalar, len(params.array))
		}
		for j, raw := range params.array {
			if raw.kind != jsonNull && (raw.kind != jsonObject || len(raw.object) != 2) {
				return nil, false
			}
			p, ok := materializeDefault(raw)
			if !ok {
				return nil, false
			}
			s.Params[j] = p
		}
		list[i] = s
	}
	return list, true
}

func (scanner *encodingSizeScanner) scanRunSQL(path string, op migrations.RunSQL) error {
	if err := scanner.addString(path, op.AppLabel); err != nil {
		return err
	}
	for _, list := range [][]migrations.SQLStatement{op.Forward, op.Reverse} {
		nodes, size, err := migrationsql.Resources(list)
		if err != nil {
			return encodeFailure(path, "%v", err)
		}
		if err := scanner.addStructural(path, uint64(size+nodes)); err != nil {
			return err
		}
	}
	return nil
}
