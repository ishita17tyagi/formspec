# FormSpec

FormSpec is a configuration-driven specification for annotating U.S. tax forms so that a generic rendering engine can populate PDF forms from structured taxpayer data.

FormSpec does not render PDFs. It defines the contract between taxpayer data and a renderer: where fields live on a page, how their values are resolved and formatted, and under what conditions they should appear. A renderer built against this specification can support a new form by adding a new annotation file — no code changes required.

---

## 1. Project Overview

Filling a PDF tax form programmatically requires answering the same questions for every field, on every form: Where does this value come from in the data model? How should it be formatted? Where on the page does it go? Should it render at all?

Historically, these answers get hardcoded into renderer logic — one code path per form, often one per field. This couples data structure, formatting rules, and PDF geometry directly to application code, making every new form or form revision a code change.

FormSpec separates these concerns into a declarative annotation file. The renderer becomes generic: it reads an annotation file, resolves values against a taxpayer dataset, and draws them at the specified coordinates. All form-specific knowledge lives in configuration, not code.

## 2. Motivation

Without a specification, a typical implementation looks like this:

```go
if form == "1040" {
    canvas.DrawText(taxpayer.FirstName, 72, 700)
    canvas.DrawText(formatCurrency(taxpayer.Wages), 460, 610)
    // ...repeated per field, per form
}
```

Every new form, every form revision, and every field change requires touching renderer code. FormSpec inverts this: the renderer is written once, and form-specific behavior lives entirely in annotation files.

```go
annotation := formspec.Load("forms/1040-2024.json")
renderer.Render(annotation, taxpayerData)
```

Adding support for a new form means authoring a new annotation file. The renderer does not change.

## 3. High-Level Architecture

```mermaid
flowchart TD
    A[Taxpayer Data] --> B[Annotation Specification]
    B --> C[Rendering Engine]
    C --> D[Filled PDF]
```

The annotation specification is the boundary between data and output. It knows nothing about how the renderer draws PDFs, and the renderer knows nothing about tax forms — it only knows how to interpret an annotation file.

## 4. Design Principles

**Configuration over code.** Form-specific behavior lives in annotation files, not in the renderer, keeping the renderer stable as the set of supported forms grows.

**Separation of concerns.** Where a value comes from (binding), how it's displayed (formatting), where it's drawn (position), and whether it's drawn at all (visibility) are independent — changing one never requires touching another.

**Single responsibility.** Each object does one thing — a `Resolver` interprets a source path, a `Transformation` performs one presentation-level operation, a `BoundingBox` describes one rectangle.

**Composition.** Fields are assembled from smaller, reusable objects rather than defined as flat records, keeping individual pieces simple and reusable via `defaults`.

**Extensibility.** New resolver types, transformation types, or field types can be added without breaking existing annotation files, because each is an open enum with room to grow.

**Convention over configuration.** FormSpec reuses established standards — JSONPath for data references, `x`/`y`/`width`/`height` for geometry, semantic versioning for schema versions — instead of inventing new syntax.

## 5. Core Concepts

The annotation document is a strict hierarchy:

```mermaid
flowchart TD
    FA[FormAnnotation] --> M[Metadata]
    FA --> DF[Defaults]
    FA --> P[Pages]
    P --> F[Fields]
    F --> B[Binding]
    F --> PO[Position]
    F --> V[Validation]
    F --> VI[Visibility]
```

- **Form** — the root annotation document (`FormAnnotation`), identified by `metadata` and made up of one or more pages.
- **Page** — a single page of the physical form, with its own dimensions and a list of fields.
- **Field** — a single annotated box: an id, a type, and the binding/position/validation/visibility that describe it.
- **Binding** — the lifecycle that produces a field's final value.
- **Position** — where the field's value is drawn, independent of what that value is.
- **Validation** — structural constraints on the rendered value — not tax-rule validation.
- **Visibility** — a lightweight condition determining whether a field renders at all.

This section is a conceptual map; `annotation-schema.json` remains the source of truth for property definitions.

## 6. Binding Pipeline

A field's rendered value is produced by a fixed pipeline:

```mermaid
flowchart LR
    A[Source] --> B[Resolver]
    B --> C[Transformations]
    C --> D[Formatting]
    D --> E[Fallback]
    E --> F[Final Value]
```

- **Source** — a path into the taxpayer dataset (currently JSONPath, e.g. `$.income.wages`).
- **Resolver** — interprets the source against the dataset. JSONPath is the only implementation today; the schema anticipates others (XML, SQL, API).
- **Transformations** — an ordered, presentation-only pipeline (`trim`, `formatDate`, `padLeft`, etc.). No loops, no user-defined functions, no business logic.
- **Formatting** — display rules applied to the transformed value: currency style, precision, date pattern, alignment, font overrides.
- **Fallback** — used only when the source cannot be resolved.

## 7. Repository Structure

```text
.
├── annotation-schema.json     # JSON Schema (Draft 2020-12) defining the annotation format
├── models.go                  # Go data models generated from the schema
├── examples/
│   ├── sample-taxpayer-data.json   # Representative nested taxpayer dataset
│   └── sample-annotation.json      # Reference annotation demonstrating the schema's capabilities
├── docs/
│   └── renderer.md            # Architectural guide for implementing a renderer
└── assets/                    # Supporting diagrams and preview images
```

`annotation-schema.json` is the source of truth. `models.go` and any future language bindings are derived from it and must stay in sync.

## 8. Quick Start

1. **Model your taxpayer data** as a nested JSON document.
2. **Author an annotation file** describing the form: pages, fields, bindings, positions, and any validation or visibility rules.
3. **Load the annotation file** into your application using the generated data models.
4. **Implement or reuse a renderer** that walks the annotation, resolves bindings against your data, and draws each field onto the target PDF.
5. **Render the PDF**, producing a filled form with no form-specific code in the renderer.

Steps 3–5 are the responsibility of a rendering engine built against this specification; FormSpec defines the contract, not the implementation. See [`docs/renderer.md`](docs/renderer.md) for the full renderer contract.

## 9. Reference Example

The `examples/` directory contains a canonical, end-to-end example:

- `sample-taxpayer-data.json` — a realistic (fictional) taxpayer dataset covering identity, address, filing status, income, refund, and banking information.
- `sample-annotation.json` — an annotation file for a subset of Form 1040 that exercises the specification's major features: simple and nested JSONPath bindings, multiple field types, rotated positioning, validation rules, a visibility condition, fallback values, and several transformation pipelines.

## 10. Future Enhancements

- Relative/anchor-based positioning, to reduce coordinate duplication across similar forms
- A visual annotation editor for building annotation files without hand-writing JSON
- OCR-assisted annotation generation from scanned PDF forms
- Additional resolver implementations (XML, SQL, API) as described in the schema
- Tooling for migrating annotation files across schema versions

## 11. License

This project is licensed under the [MIT License](LICENSE).