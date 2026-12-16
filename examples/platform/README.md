# @acme/platform

The services of Acme, the tables that they read and write, and the data that
those tables hold. The platform team owns this package. It depends on
`@acme/org` for the teams.

- [Service](defs/service.of.yaml#Service) is the center of the model. Each
  service is owned by a team and can depend on other services.
- [Table](defs/table.of.yaml#Table) and
  [DataClass](defs/table.of.yaml#DataClass) tell which sorts of data each
  table holds.
- The privacy topic tells which data classes each service handles: read
  [Personal data](defs/personal-data.of.md).
- The backups topic keeps each backup in a region that allows it: read
  [Backups](defs/backups.of.md).

The files in `docs/examples/` describe particular cases, and the tests in
`tests/` check the rules.
