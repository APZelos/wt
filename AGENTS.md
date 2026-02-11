# AGENTS.md

## Validations

Your changes should be accompanied by the appropriate validations that ensure that the intended behavior/functionality behaves as expected both on happy and unhappy paths.
You should also always ensure that the rest of the functionality has not being broken after your changes.

Always run `make build` and `make test` after you applied any changes as well as when your tasks is done and fix any errors.

## Go

### Best practices

- In general interfaces should be declared at the consumer level and not the implementation level

### Testing

When you need create, modify or review tests refer to [TESTING](TESTING.md) for guides, best practises and anti-patterns

## btca

When you need up-to-date information about technologies used in this project, use btca to query source repositories directly.

**Available resources**: cobra, testify, bubbleTea, bubbles, lipGloss, goToml, fuzzy

### Usage

```bash
btca ask -r <resource> -q "<question>"
```

Use multiple `-r` flags to query multiple resources at once:

```bash
btca ask -r bubbleTea -r bubbles -q "How do I integrate Bubble Tea with Bubbles components?"
```
