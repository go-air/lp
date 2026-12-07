# lp

`lp` is a Go library for writing a design down as a small model, searching the
model whole, and holding the code to it.

- **Package `lp`** (`github.com/go-air/lp`): models, facts, steps and statements;
  `Explore` searches every reachable state; markers let running code say which
  step it takes, and `Follow` sets a run beside the model. It imports only the
  standard library. Start with the package documentation: `go doc github.com/go-air/lp`.
- **Package `lp/static`** (`github.com/go-air/lp/static`): the prover. It reads
  marked Go source and shows, with [go-air/reach](https://github.com/go-air/reach),
  that the code of a step does only what the model's step allows. See
  `static/DESIGN.md` and `static/STATIC.md`.

The markers do nothing unless built with `-tags proof`.

## Tests

```sh
go test .                 # the library
go test -tags proof .     # with the markers on
go test ./static/...      # the prover (slow)
```

## History

`lp` was written inside [viff](https://github.com/signadot/viff) as
`internal/lp`; the history here is that directory's. Licensed under Apache-2.0.
