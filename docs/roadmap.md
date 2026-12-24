# Roadmap

- **Other components than schemas:** renaming a response, a parameter or
  another component, and moving inline ones into `components`, with every
  reference rewritten as for a schema.
- **Redirecting a schema onto its alias:** where `Alias` is only a `$ref` to
  `Old`, redirecting `Old` onto `Alias` leaves an alias of itself, and the
  document no longer loads. It should be refused, as other impossible edits
  are.
- **Schemas selected by their name alone:** `RemoveUnreferenced` removes a
  schema that extends another through `allOf` even where the other's
  discriminator selects it by its name, without a `mapping`. Renaming and
  redirecting take care of that case.
