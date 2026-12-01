package templates

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"unicode/utf8"
)

// join shares the render's iteration budget with for loops. Intermediate HTML
// has its own cumulative output budget, including values only used by filters.
func (state *renderState) join(ctx context.Context, sequence, separator Value) (Value, error) {
	switch sequence.kind {
	case ValueNull, ValueBoolean, ValueInteger:
		return sequence, nil
	}
	sep, ok := separator.scalarText()
	if !ok {
		return Value{}, fmt.Errorf("join separator must be a scalar")
	}
	remaining := state.engine.limits.MaxLoopItems - state.loopItems
	if len(sequence.list) > remaining || len(sequence.object) > remaining {
		return Value{}, errLoopLimit
	}
	output := boundedOutput{limit: state.engine.limits.MaxOutputBytes - state.joinBytes}
	escapedOnly := true
	count := 0
	appendItem := func(value Value) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if count >= remaining {
			return errLoopLimit
		}
		text, ok := value.scalarText()
		if !ok {
			return fmt.Errorf("join items must be scalars")
		}
		if count > 0 {
			if err := output.appendJoinText(ctx, sep, separator.kind == ValueString); err != nil {
				return err
			}
			escapedOnly = escapedOnly && (separator.kind != ValueSafeHTML || separator.escapedText)
		}
		count++
		escapedOnly = escapedOnly && (value.kind != ValueSafeHTML || value.escapedText)
		return output.appendJoinText(ctx, text, value.kind == ValueString)
	}
	switch sequence.kind {
	case ValueList:
		for _, item := range sequence.list {
			if err := appendItem(item); err != nil {
				return Value{}, err
			}
		}
	case ValueObject:
		for _, name := range slices.Sorted(maps.Keys(sequence.object)) {
			if err := appendItem(String(name)); err != nil {
				return Value{}, err
			}
		}
	case ValueString, ValueSafeHTML:
		// A single character separated from trusted markup is ordinary text.
		for text := sequence.text; len(text) > 0; {
			_, width := utf8.DecodeRuneInString(text)
			if err := appendItem(String(text[:width])); err != nil {
				return Value{}, err
			}
			text = text[width:]
		}
	}
	state.loopItems += count
	state.joinBytes += len(output.bytes)
	return Value{kind: ValueSafeHTML, text: string(output.bytes), escapedText: escapedOnly}, nil
}

func (output *boundedOutput) appendJoinText(ctx context.Context, text string, escape bool) error {
	if len(text) > output.limit-len(output.bytes) {
		return errOutputLimit
	}
	// HTML substitutions are ASCII. Even when a chunk splits a UTF-8 code
	// point, its unmodified bytes are written consecutively.
	for len(text) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		n := min(len(text), 32<<10)
		var err error
		if escape {
			err = output.appendEscaped(text[:n])
		} else {
			err = output.append(text[:n])
		}
		if err != nil {
			return err
		}
		text = text[n:]
	}
	return nil
}
