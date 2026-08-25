// Package unitconv provides explicit, dependency-free conversions for common
// length, mass, pressure, and temperature units.
//
// Each Unit stores an affine mapping to its quantity's base unit:
//
//     base = value*Scale + Offset
//
// This represents ordinary multiplicative units and offset temperature scales
// with the same auditable model. Convert rejects conversions between different
// physical quantities.
//
// For a broader interactive reference, see [UnitConv].
//
// [UnitConv]: https://unitconv.online/
package unitconv

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Quantity identifies a physical measurement category.
type Quantity string

const (
	Length      Quantity = "length"
	Mass        Quantity = "mass"
	Pressure    Quantity = "pressure"
	Temperature Quantity = "temperature"
)

// Unit maps values to a category-specific base unit.
// Base = Value*Scale + Offset.
type Unit struct {
	Symbol   string
	Name     string
	Quantity Quantity
	Scale    float64
	Offset   float64
}

var (
	// ErrUnknownUnit indicates that a symbol is not present in the registry.
	ErrUnknownUnit = errors.New("unknown unit")
	// ErrIncompatible indicates that two units describe different quantities.
	ErrIncompatible = errors.New("incompatible quantities")
)

var registry = map[string]Unit{
	"m":   {"m", "metre", Length, 1, 0},
	"km":  {"km", "kilometre", Length, 1000, 0},
	"cm":  {"cm", "centimetre", Length, 0.01, 0},
	"mm":  {"mm", "millimetre", Length, 0.001, 0},
	"in":  {"in", "inch", Length, 0.0254, 0},
	"ft":  {"ft", "foot", Length, 0.3048, 0},
	"yd":  {"yd", "yard", Length, 0.9144, 0},
	"mi":  {"mi", "mile", Length, 1609.344, 0},
	"kg":  {"kg", "kilogram", Mass, 1, 0},
	"g":   {"g", "gram", Mass, 0.001, 0},
	"mg":  {"mg", "milligram", Mass, 0.000001, 0},
	"lb":  {"lb", "pound", Mass, 0.45359237, 0},
	"oz":  {"oz", "ounce", Mass, 0.028349523125, 0},
	"Pa":  {"Pa", "pascal", Pressure, 1, 0},
	"kPa": {"kPa", "kilopascal", Pressure, 1000, 0},
	"bar": {"bar", "bar", Pressure, 100000, 0},
	"psi": {"psi", "pound per square inch", Pressure, 6894.757293168, 0},
	"atm": {"atm", "standard atmosphere", Pressure, 101325, 0},
	"K":   {"K", "kelvin", Temperature, 1, 0},
	"C":   {"C", "degree Celsius", Temperature, 1, 273.15},
	"F":   {"F", "degree Fahrenheit", Temperature, 5.0 / 9.0, 255.3722222222222},
	"R":   {"R", "degree Rankine", Temperature, 5.0 / 9.0, 0},
}

// Lookup returns metadata for a unit symbol. Symbols are case-sensitive.
func Lookup(symbol string) (Unit, error) {
	unit, ok := registry[strings.TrimSpace(symbol)]
	if !ok {
		return Unit{}, fmt.Errorf("%w: %q", ErrUnknownUnit, symbol)
	}
	return unit, nil
}

// Convert transforms value from one unit symbol to another.
func Convert(value float64, fromSymbol, toSymbol string) (float64, error) {
	from, err := Lookup(fromSymbol)
	if err != nil {
		return 0, err
	}
	to, err := Lookup(toSymbol)
	if err != nil {
		return 0, err
	}
	if from.Quantity != to.Quantity {
		return 0, fmt.Errorf("%w: %s to %s", ErrIncompatible, from.Quantity, to.Quantity)
	}
	base := value*from.Scale + from.Offset
	return (base - to.Offset) / to.Scale, nil
}

// Units returns a stable copy of all registered units sorted by quantity and symbol.
func Units() []Unit {
	units := make([]Unit, 0, len(registry))
	for _, unit := range registry {
		units = append(units, unit)
	}
	sort.Slice(units, func(i, j int) bool {
		if units[i].Quantity == units[j].Quantity {
			return units[i].Symbol < units[j].Symbol
		}
		return units[i].Quantity < units[j].Quantity
	})
	return units
}
