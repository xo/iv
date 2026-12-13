# D46. zuzu draws a Vega-Lite spec as it draws a Vega spec

Status: Decided. Amends D44.

On 2026-11-15, a maintainer asked that `iv` draw a Vega-Lite spec too. A
file `group.vl.json` stopped with `mime type "application/json": not
supported`. The `zuzu` decoder now claims a file whose name ends in
`.vl.json`, in any case, with the mime type `application/vnd.vegalite+json`,
and draws it with the Vega-Lite dialect of zuzu. A Vega-Lite spec reads its
data by url with the same loader as a Vega spec (D44), and `--zuzu-data`
sets its root too (D45). `testdata/zuzu/sales.vl.json` is the chart of
`sales.vg.json` in Vega-Lite, and reads the same data.
