package devvm

import (
	"fmt"
	"maps"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

func useStdlib(i *interp.Interpreter) error {
	// Yaegi ships both generic source and an empty binary package for
	// slices. The latter shadows the source when imported under an alias.
	stdlibSymbols := maps.Clone(stdlib.Symbols)
	delete(stdlibSymbols, "slices/slices")
	if err := i.Use(stdlibSymbols); err != nil {
		return err
	}
	// Yaegi's bundled slices implementation calls the Go 1.21 clear builtin,
	// which the interpreter does not define. Clear only the obsolete range
	// selected by the library, using the actual runtime element type.
	if _, err := i.Eval(`package slices
import "reflect"
func clear(s any) { reflect.ValueOf(s).Clear() }
`); err != nil {
		return fmt.Errorf("loading slice helpers: %w", err)
	}
	return nil
}
