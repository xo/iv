# D45. --zuzu-data sets the directory that a Vega spec reads its data from

Status: Decided. Amends D44.

On 2026-11-15, a maintainer asked for an option that sets another directory
as the root of the data of a Vega spec. `--zuzu-data DIR` does that. Empty,
the default, keeps D44: the root is the directory of the spec.

With `--zuzu-data`, `iv` opens `DIR` with `os.Root`, and a url is a path
under `DIR`. The rules of D44 still hold: a path that leaves `DIR`, through
`..` or a symbolic link, and a url with a scheme are refused. A spec that is
not a file on disk, such as a file in an archive, also reads its data from
`DIR`, because the user named the directory. A `DIR` that does not exist is
an error.
