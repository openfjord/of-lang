# @acme/org

The teams of Acme and the regions where they work. The people team owns this
package.

- [Team](defs/team.of.yaml#Team) is a group of people who build and run
  services.
- [Region](defs/team.of.yaml#Region) is a part of the world where the
  company sells its product.

The package exports both kinds, so that `@acme/platform` can say which team
owns each service.
