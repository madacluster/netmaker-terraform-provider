---
name: add-resource
description: Add a new Terraform resource or data source to the Netmaker provider, or expose a new Netmaker API entity. Covers the helper client, schema mapping, registration, tests, examples and docs.
---

Use `helper/node.go` (egress) with `internal/provider/resource_egress.go` as the layout reference, but not its error handling (see step 2).

1. **`helper/<entity>.go`**
   - API methods on `*Client`, sent through `c.doRequest`, using structs from `github.com/gravitl/netmaker/models`. `doRequest` treats every status except 200 as an error.
   - `Create<X>Schema()`: give every attribute a `Description`, since it feeds the generated docs. Mark secrets `Sensitive`.
   - `Create<X>FromSchema(d)`: schema to model. `TypeList` values arrive as `[]interface{}` and `TypeSet` as `*schema.Set`, never `[]string`.
   - `Set<X>SchemaData(d, ...)`: model to schema. Set every attribute and return the `d.Set` errors.
2. **`internal/provider/resource_<x>.go` or `data_source_<x>.go`**
   - Get the client with `meta.(*helper.Client)`.
   - For resources, wrap the schema in `addLastupdated(...)`.
   - Write a real `Description`. Don't copy the "Sample resource in the Terraform provider scaffolding." placeholder.
   - Don't copy `if helper.Set...(d, x) != nil { return diag.FromErr(err) }` from existing resources: it returns the outer nil `err` and hides the failure. Use `if err := ...; err != nil`.
   - Handle a lookup that returns `nil, nil` (as `GetKey` does) before dereferencing it.
   - Use the same ID format in Create and Read.
3. **Register** it in `ResourcesMap` or `DataSourcesMap` in `internal/provider/provider.go` as `netmaker_<x>`.
4. **Test** in `internal/provider/<file>_test.go`, using `providerFactories`. Create prerequisites in the test's own HCL or with `CreateTestData`, and don't rely on objects left by other tests.
5. **Example** in `examples/resources/netmaker_<x>/resource.tf` or `examples/data-sources/netmaker_<x>/data-source.tf`. Don't put real credentials in it, because it is published in the docs.
6. **Verify** offline: `make lint` and `go test ./internal/provider/ -run '^TestProvider$' -count=1`.
7. **Docs**: run `go generate` if `terraform` is on PATH; otherwise tell the user the docs still need regenerating. Never hand-edit `docs/`.

Tell the user that the acceptance tests still need a live server, and that they can run `/acceptance-test` for that.
