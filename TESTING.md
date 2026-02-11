# Testing

Tests should clearly describe **what the system should do**.  
A failing test should be understandable from the test output alone.

- Use **`Test_<Subject>`** for the Go test function
- Use **`t.Run("should …")`** to describe behavior
- Put **conditions and expectations** in the subtest name, not the function name

## Package

Tests should most of the time follow the `[package_name]_test` pattern and not be in the same base package as the implementation. That way we avoid testing implementation details.

## Format

```go
func Test_<Subject>(t *testing.T) {
    t.Run("should <expected behavior> [when/if <condition>]", func(t *testing.T) {
        ...
    })
}
```

## Good Examples

### Single Behavior

```go
func Test_Login(t *testing.T) {
    t.Run("should fail when password is invalid", func(t *testing.T) {
        ...
    })
}
```

### Multiple Behaviors for the Same Subject

```go
func Test_UserCreation(t *testing.T) {
    t.Run("should succeed with valid input", func(t *testing.T) {
        ...
    })

    t.Run("should fail when email is missing", func(t *testing.T) {
        ...
    })
}
```

### Table‑Driven Tests

```go
func Test_IsValidEmail(t *testing.T) {
    tests := []struct {
        name  string
        email string
    }{
        {"should return false for empty string", ""},
        {"should return false for missing at symbol", "user.example.com"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ...
        })
    }
}
```

## When `Test_<Subject>` Is Enough

Use **only `Test_<Subject>`** (no subtests) when:

- There is **exactly one obvious behavior**
- No meaningful conditions or variants exist
- Adding a `t.Run` would add no clarity

### Acceptable

```go
func Test_NewUUID(t *testing.T) {
    ...
}
```

```go
func Test_DefaultConfig(t *testing.T) {
    ...
}
```

## When `t.Run("should …")` Is Required

Use subtests when:

- There are **multiple behaviors or outcomes**
- Inputs vary
- Error vs success cases exist
- The behavior needs explanation

### Required

```go
func Test_ParseDate(t *testing.T) {
    t.Run("should return error for invalid format", func(t *testing.T) {
        ...
    })

    t.Run("should parse RFC3339 dates", func(t *testing.T) {
        ...
    })
}
```

## Bad Examples

```go
func TestLogin(t *testing.T)                  // Too vague
func TestUserCreation(t *testing.T)           // Missing behavior
func Test_ShouldFail(t *testing.T)            // Meaningless
t.Run("invalid password", ...)                // Missing “should”
t.Run("calls repository save", ...)            // Tests implementation detail
```

## Naming Rules

- Subtest names must start with **`should`**
- Describe **observable behavior**
- Use business language
- Do not describe mocks or internal calls
- Do not restate the subject in the subtest

## Quick Checklist

Before committing:

- Does the subtest name explain the failure?
- Is the behavior clear without reading the test body?
- Are similar tests named consistently?
