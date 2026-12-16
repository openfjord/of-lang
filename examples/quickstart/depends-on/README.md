# @acme/depends-on

The package of the quickstart: services, and which service depends on which.

- [Service](defs/services.of.yaml#Service) is a program that runs in
  production and answers requests.
- [dependsOn](defs/services.of.yaml#dependsOn) chains: a service depends on
  what its dependencies depend on.

The facts in [docs/examples/facts.of.yaml](docs/examples/facts.of.yaml) state that
checkout depends on orders, and orders on the database. The tool concludes
that checkout depends on the database.
