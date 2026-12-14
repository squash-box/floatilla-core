module github.com/squash-box/floatilla-core

go 1.27

// gen/go is its own module (ADR-0014); core builds against the copy in this
// repo.
replace github.com/squash-box/floatilla-core/gen/go => ./gen/go

require (
	github.com/squash-box/floatilla-core/gen/go v0.0.0-00010101000000-000000000000
	google.golang.org/protobuf v1.36.12
)
