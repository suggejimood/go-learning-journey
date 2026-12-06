# Go Learning Journey

[![CI](https://github.com/suggejimood/go-learning-journey/actions/workflows/ci.yml/badge.svg)](https://github.com/suggejimood/go-learning-journey/actions/workflows/ci.yml)

🇹🇷 [Türkçe](README.tr.md)

A structured walkthrough of the Go language: each topic is its own package with runnable tests and examples.

## Topics

| # | Topic | Status |
|---|---|---|
| 01 | [Basics](./01-basics) | ⬜ |
| 02 | [Control Flow](./02-control-flow) | ⬜ |
| 03 | [Functions](./03-functions) | ⬜ |
| 04 | [Collections](./04-collections) | ⬜ |
| 05 | [Strings Runes](./05-strings-runes) | ⬜ |
| 06 | [Structs Methods](./06-structs-methods) | ⬜ |
| 07 | [Interfaces](./07-interfaces) | ⬜ |
| 08 | [Errors](./08-errors) | ⬜ |
| 09 | [Packages Modules](./09-packages-modules) | ⬜ |
| 10 | [Generics](./10-generics) | ⬜ |
| 11 | [Concurrency Basics](./11-concurrency-basics) | ⬜ |
| 12 | [Concurrency Patterns](./12-concurrency-patterns) | ⬜ |
| 13 | [Testing](./13-testing) | ⬜ |
| 14 | [Io Json](./14-io-json) | ⬜ |
| 15 | [Time](./15-time) | ⬜ |
| 16 | [Net Http](./16-net-http) | ⬜ |

## Exercises

- [word-counter](./exercises/word-counter)
- [url-checker](./exercises/url-checker)
- [in-memory-kv](./exercises/in-memory-kv)
- [cli-todo](./exercises/cli-todo)

## Run

```bash
make test    # go test ./...
make race    # with race detector
make lint    # golangci-lint
```
