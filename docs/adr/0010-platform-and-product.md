# 10. The core split into platform and product

- Status: accepted. It refines the core's layout from [ADR 1](0001-hexagonal-architecture.md). The adapters and the web app are split in a later change (the TODO.md item "Take the `platform` and `product` split out from the core").
- Date: 2026-12-02

## Context

ADR 1 split the core by layer: `domain` (entities and business rules), `ports` (interfaces), and `app` (use cases). Each layer then held two kinds of code side by side:

- **The machinery any product needs:** accounts, sessions, sign-in codes, workspaces, plans and entitlements, billing, and the domain errors. Domain-driven design calls these the *generic subdomains*: every product has them, and they work the same way in each.
- **The code for the problem the product exists to solve:** today, only the sample's `Item`. Domain-driven design calls this the *core domain*: it's what makes one product different from another.

Mixing them made both harder to think about. A developer starting a product from the template had to pick their own code out from the template's in every layer, and nothing stopped the machinery from coming to depend on one product's entities.

## Decision

Split the core by kind first, then by layer:

```
internal/core/
  platform/{domain,ports,app}   the machinery: accounts, sessions, sign-in codes, workspaces,
                                plans and entitlements, billing, domain errors, Clock, IDGenerator
  product/{domain,ports,app}    the product's own code (the sample's Item)
```

- **`product` may import `platform`, and `platform` never imports `product`.** depguard in `.golangci.yml` enforces this (the `platform` rule) on every lint run, for the platform's tests as well. The layer rules from ADR 1 still apply within each half. For example, neither half's `domain` may import any `ports` or `app` package.
- **Anything both halves use lives in `platform`,** such as the domain errors, `WorkspaceID`, and `WorkspaceRepository`, which a product repository embeds. There's no third, shared tier: `product` depends on `platform` anyway, and a `common` package tends to fill with whatever is hard to place. If `platform` grows large, it can be split inside itself (for example `platform/accounts`).
- **Package names.** The two halves' packages share names (`domain`, `ports`, and `app`), and Go refers to a package by its last name only, so `platform.ports.Clock` isn't possible. A file that uses only one half imports it by its plain name. A file that needs both keeps the product's plain names and renames the platform's, always as `platformdomain`, `platformports`, and `platformapp`. golangci-lint's `importas` check enforces the three names. Its `no-unaliased` setting is off, so a plain import stays allowed, and only a different alias fails. The product's code, which a developer writes day to day, stays short, and a long name shows that something comes from the platform. Go's naming rules allow no capital letters or underscores in an alias, and lowercase names run together are the usual Go way (Kubernetes' `metav1`, `apierrors`).
- **Each package has a `doc.go`** holding its package comment, so the product's packages keep their description when `task init -- --remove-sample` deletes the sample's files.

## Consequences

- A developer replacing the sample works in `internal/core/product/`, and can leave `platform/` alone until they need to change the machinery.
- `--remove-sample` leaves `product/{domain,ports,app}` holding only their `doc.go` files, ready for the product's first entity.
- About 20 files outside the core use both halves, and import the platform's packages with the long names.
- The adapters (REST handlers, storage, CLI, and TUI) and the web app still mix both kinds of code. Splitting them is the next change.
