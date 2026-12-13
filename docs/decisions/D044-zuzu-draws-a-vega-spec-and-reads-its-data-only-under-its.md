# D44. zuzu draws a Vega spec, and reads its data only under its directory

Status: Decided. Amended by D45. Amended by D46.

On 2026-11-15, a maintainer asked that `iv` draw a Vega spec with zuzu, and
that the spec read its data only from the directory of the spec and the
directories under it.

The `zuzu` decoder claims a file whose name ends in `.vg.json`, in any case,
with the mime type `application/vnd.vega+json`. The extension of such a file
is `json`, which says nothing, so the whole ending of the name decides. A
json file with another name is not claimed, even with the `$schema` of Vega.
`--force-mime application/vnd.vega+json` draws a spec with another name.

zuzu reads no file of its own (zuzu D25). A spec names its data by url, and
the program gives zuzu a loader. `iv` opens the directory of the spec with
`os.Root`, and gives zuzu `zuzu.FSLoader(root.FS())`. The root refuses a path
that leaves the directory, through `..` or through a symbolic link that
points out of it. `FSLoader` refuses a url with a scheme, such as `https:`,
and reads a leading `/` as the directory of the spec.

Only a file on disk gets a loader. The path name of a file in an archive is
a name in the archive, and the directory of that name could be any directory
on disk. So the pipeline marks the file that `DecodeFile` opens with
`ivctx.WithFile`, and clears the mark for a file of a set. A spec that is not
a file on disk reads no data by url, and zuzu returns `zuzu.ErrNoLoader`.

`testdata/zuzu/sales.vg.json` reads `testdata/zuzu/data/sales.csv`.
`TestVegaData` tests a subdirectory, a leading `/`, `..`, a symbolic link
that points out, a url with a scheme, and a spec that is not a file on disk.
