# unitconv-go

A small, dependency-free Go module for auditable conversions across common length, mass, pressure, and temperature units.

## Design

Every unit uses one explicit affine mapping to its category base unit:

```text
base = value × scale + offset
```

This supports ordinary multiplicative units and offset temperature scales without hidden branching. Symbols are case-sensitive, and conversions across incompatible quantities return a typed error.

```go
kilometres, err := unitconv.Convert(2.5, "mi", "km")
celsius, err := unitconv.Convert(68, "F", "C")
```

The package includes reference conversions, affine-temperature checks, error cases, examples, registry-copy validation, and round trips across all four categories.

For more measurement categories and interactive formula references, use the [UnitConv unit converter](https://unitconv.online/).

## License

MIT
