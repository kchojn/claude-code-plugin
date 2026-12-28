# Derived types

Use when the same shape is typed out in several places (a request body, a form model, a row, a view model) and the
copies drift apart when one of them changes. Written with TypeScript in mind; it works in any language that can build
one type from another.

```
Find every place in this codebase where a type is written out again when it could be derived from one that already exists: by extending it, narrowing it, or picking or omitting some of its properties. Derive the type wherever both describe the same thing and must change together, so that each fact has one source of truth. Leave two types apart when they only look alike today and belong to different layers or owners: deriving one from the other would couple code that should change separately. First list what you found, with file and line and your ruling for each. Then make the changes and run the type check.
```
