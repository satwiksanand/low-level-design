# Goal

Write code in such a way that it is:

> **Readable**
>
> Your colleagues as well as your future self should be comfortable with going through the code that you have written today.
>
> - Favor clarity over cleverness. Use descriptive naming, small functions, and shallow nesting.
> - Structure packages and modules so the intent of the code is obvious without needing excessive comments.
> - Keep formatting consistent and idiomatic to the language.

> **Extensible**
>
> Adding new features or adapting to changing requirements should require minimal changes to existing, working code.
>
> - Depend on abstractions (like small interfaces) rather than concrete implementations.
> - Keep components loosely coupled with clear boundaries and single responsibilities.
> - Avoid premature abstraction: design for extension where change is likely, not everywhere.

> **Code Correctness**
>
> The code must reliably fulfill its contract across normal flows, edge cases, and failure states.
>
> - Enforce invariants early (e.g., via constructors and strong typing) so invalid states are impossible to represent.
> - Handle errors explicitly and fail gracefully instead of swallowing failures.
> - Account for concurrency, race conditions, and resource cleanup.
> - Back the behavior with automated tests (unit, integration, and edge-case tests) so correctness is verifiable, not assumed.
