# Renderer Design

**Status:** Stable — describes the required contract for any FormSpec-compatible renderer.

This document specifies how a rendering engine must interpret and execute a FormSpec annotation. It assumes familiarity with `annotation-schema.json` and the concepts introduced in the README. It does not repeat schema property definitions — it defines the *behavior* a conforming renderer must exhibit.

---

## 1. Renderer Responsibilities

A conforming renderer is responsible for:

- Loading and parsing an annotation document
- Loading the taxpayer dataset it will render against
- Iterating pages and fields in a deterministic order
- Evaluating each field's `visibility` condition
- Resolving each field's `binding.source` against the taxpayer dataset
- Applying the field's `transformations` pipeline, in order
- Applying `formatting` to produce the final display value
- Applying `fallback` when resolution fails
- Drawing the final value at the field's `position`

A conforming renderer is explicitly **not** responsible for:

- Tax calculations or any domain-specific business rules
- Validating the correctness of taxpayer data (structural `validation` on the rendered value is optional and advisory, not a data-quality gate)
- OCR or any form of data extraction
- Determining eligibility, filing rules, or anything that requires understanding what a tax form *means*

The renderer's four collaborators and how they interact for a single render call:

```mermaid
sequenceDiagram
    participant Caller
    participant Renderer
    participant Annotation
    participant Data as Taxpayer Data
    Caller->>Renderer: render(annotation, data)
    Renderer->>Annotation: read pages/fields
    Renderer->>Data: resolve field sources
    Renderer-->>Caller: filled PDF
```

Any logic that requires knowing what "wages" or "filing status" mean belongs in the annotation file or upstream of the renderer — never in renderer code.

---

## 2. Rendering Lifecycle

```mermaid
flowchart TD
    A[Load Annotation] --> B[Load Taxpayer Data]
    B --> C[Iterate Pages in order]
    C --> D[Iterate Fields in order]
    D --> E{Visibility true?}
    E -- No --> D
    E -- Yes --> F[Resolve Source]
    F --> G[Apply Transformations]
    G --> H[Apply Formatting]
    H --> I[Apply Fallback if unresolved]
    I --> J[Draw Value at Position]
    J --> D
    D -- Fields remain --> D
    C -- Pages remain --> C
    C -- Done --> K[Output Filled PDF]
```

The lifecycle is linear and per-field. There is no cross-field dependency in the core contract: each field is resolved and drawn independently, keeping the renderer stateless with respect to field ordering (§4) and safe to parallelize (§9–10).

---

## 3. Binding Pipeline

Each field's `binding` passes through five stages to produce a final render value:

```mermaid
flowchart LR
    A[Source] --> B[Resolver]
    B --> C[Transformation Pipeline]
    C --> D[Formatting]
    D --> E[Fallback]
    E --> F[Final Render Value]
```

- **Source** — a path string identifying where the raw value lives in the taxpayer dataset. The renderer delegates interpretation to the resolver.
- **Resolver** — takes `source` and the dataset, returning a resolved value or a resolution failure. It's the only stage aware of source syntax.
- **Transformation Pipeline** — an ordered list of pure, single-input/single-output operations, each receiving the previous one's output. Runs only on a successfully resolved value; skipped entirely on resolution failure.
- **Formatting** — a final, non-chained shaping step (currency style, precision, date pattern, alignment, font) applied after transformations. Distinct from transformations: transformations reshape data, formatting shapes *display*.
- **Fallback** — applied only when the source could not be resolved or resolved to null/undefined. Fallback values are used as-is and are **not** re-passed through transformations or formatting.

---

## 4. Page Processing

- **Page ordering**: ascending `pageNumber`. The renderer must not reorder pages based on content.
- **Field ordering**: array order within a page. Affects draw sequence only (relevant for overlapping fields), not correctness — fields must not depend on side effects from other fields.
- **Determinism**: the same annotation and taxpayer dataset must always produce the same output. No wall-clock time, randomness, or external I/O may influence resolution, transformation, formatting, or positioning.
- **Coordinate handling**: coordinates are page-local, per each page's `dimensions` and `unit`. Never assume a global coordinate space or apply one page's unit to another.

---

## 5. Position Resolution

Position answers only "where," never "what" — it has no knowledge of the field's resolved value, type, or formatting.

- **Bounding Box**: `x`, `y`, `width`, `height` define an axis-aligned rectangle in the page's declared unit, measured from the page's bottom-left origin. How content is fit or clipped within the box is an implementation detail, not specified here.
- **Rotation**: optional clockwise rotation, in degrees, around the bounding box. An absent `rotation` must be treated as `0`.
- **Coordinate system**: resolved purely from `boundingBox` and `rotation` — no implicit offsets, scaling, or unit conversion beyond `dimensions.unit`. How a given PDF library expresses these coordinates internally is an implementation concern outside this document's scope.

---

## 6. Visibility Evaluation

Visibility must be evaluated **before** any other stage of the binding pipeline — a hard ordering requirement, not an optimization.

- Absent `visibility` → field always renders.
- `visibility.condition` evaluates `false` → field is skipped entirely: no draw call, no side effects.
- `visibility.condition` references unresolvable data → treat as an error per §7, not as an implicit `true` or `false`.

This ordering exists for both correctness (a hidden field's binding may legitimately reference nonexistent data) and performance (skipping avoids unnecessary resolver/transformation work).

---

## 7. Error Handling

The renderer must prefer graceful degradation over crashing. A malformed or incomplete taxpayer dataset should not abort rendering of an entire form.

| Situation | Recommended behavior |
|---|---|
| Source cannot be resolved (missing path) | Treat as unresolved; apply `fallback`. If no fallback, render an empty value. |
| Resolver reports invalid source syntax | Field-level error; apply `fallback` if present, otherwise skip drawing. Do not abort the page or document. |
| Unsupported transformation type | Field-level error, typically indicating a schema-version mismatch (§8). Surface distinctly from a data-resolution failure. |
| Formatting failure (e.g. malformed date, non-numeric currency) | Field-level error; fall back to the unformatted value if reasonable, or to `fallback` if defined. |
| Visibility condition fails to evaluate | Field-level error; safest default is to skip rendering rather than guess visibility. |

A single field's failure must be isolated — it must not prevent other fields, other pages, or the overall document from rendering. Renderers should surface per-field errors (a report or log) without failing the overall render.

---

## 8. Extensibility

- **New resolvers** (XML, SQL, API): dispatched on `resolver.type`. Adding one means registering a new implementation, not modifying the pipeline that consumes its output.
- **New transformations**: each is an isolated, pure function keyed by `type`. Adding one means registering a new function; existing pipelines are unaffected.
- **New field types**: primarily affects how the final value is *drawn*, not how it moves through the binding pipeline. Adding one means adding a new draw-stage handler.
- **Renderer plugins**: since every stage is dispatched by a type string rather than hardcoded, each stage can be exposed as a registration point for consumers.

The unifying principle: extensibility comes from adding new type handlers, never from modifying the pipeline shape itself. If a requirement seems to need a change to §2's lifecycle, that's a signal it belongs in the schema, not the renderer.

---

## 9. Performance Considerations

- **Caching compiled source expressions**: cache parsed JSONPath (or other resolver syntax) expressions keyed by the source string, since the same annotation is often rendered repeatedly.
- **Precompiled transformation pipelines**: a field's transformation list is static once loaded — resolve the list of transformation functions once at load time rather than dispatching by string per render.
- **Lazy evaluation**: because visibility is evaluated first (§6), no resolver, transformation, or formatting work should occur for fields that end up hidden.
- **Immutable annotation loading**: treating a loaded annotation as immutable (see §10) allows safe caching and reuse of derived structures across multiple render calls.

---

## 10. Thread Safety

An annotation, once loaded, is immutable configuration:

- A single loaded annotation may be shared and reused across concurrent rendering requests, provided the renderer never mutates it during rendering.
- Per-request state (the taxpayer dataset, in-flight resolved values, draw output) must be isolated per render call, never shared between concurrent requests.
- Any caches derived from the annotation (§9) should be read-only during a render call, populated at load time or via a thread-safe memoization strategy.

This document does not prescribe a specific concurrency model — only the invariant that annotation data is read-only during rendering.

---

## 11. Future Evolution

Because the annotation format has no dependency on any specific output technology, the same annotation should be usable by renderers other than a PDF renderer:

- **Streaming renderers**, producing output incrementally
- **HTML renderers**, mapping fields to a styled HTML representation
- **Image renderers**, rasterizing the form as one image per page
- **Printer backends**, driving physical print output directly

Each only needs to implement the draw stage differently — the binding pipeline, visibility evaluation, and lifecycle stay identical. A new output target should never require a schema change.

---

## Reference Pseudocode

```text
function renderForm(annotation, taxpayerData):
    for page in annotation.pages (ascending pageNumber):
        for field in page.fields (array order):

            if field.visibility exists:
                visible = evaluate(field.visibility.condition, taxpayerData)
                if visible == false:
                    continue   # skip field entirely, no further work

            resolved = resolve(field.binding.source, field.binding.resolver, taxpayerData)

            if resolved.failed:
                value = field.binding.fallback ?? emptyValue
            else:
                value = resolved.value
                for transformation in field.binding.transformations:
                    value = applyTransformation(transformation, value)
                value = applyFormatting(field.binding.formatting, value)

            draw(
                value,
                field.type,
                field.position.boundingBox,
                field.position.rotation ?? 0,
                page.dimensions
            )

    return finalizeDocument()
```

This pseudocode mirrors §2–§3 exactly and is the minimum control flow a conforming renderer must implement, regardless of language or PDF library.