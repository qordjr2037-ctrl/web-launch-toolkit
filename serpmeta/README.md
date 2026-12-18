# serpmeta

Go package that estimates how a page title and meta description will look on a desktop Google results page: pixel width (Arial, 20px titles and 14px snippets), where Google is likely to cut them with "...", and common problems such as a missing keyword or a word repeated three times.

The same folder has a dependency-free JavaScript version (`index.js`) with a command line tool (`cli.js`).

```
go get github.com/qordjr2037-ctrl/web-launch-toolkit/serpmeta
```

```go
r := serpmeta.Check(
	"Brake pad replacement: cost, time and doing it yourself",
	"How much a brake pad replacement costs at a shop versus at home...",
	"brake pad replacement",
)
fmt.Printf("%.0fpx %s\n", r.TitlePx, r.TitleShown)
for _, is := range r.Issues {
	fmt.Println(is.Field, is.Code, is.Message)
}
```

```js
const { check } = require('./serpmeta/index.js');
const r = check('Brake pad replacement: cost, time and doing it yourself', 'How much a brake pad replacement costs at a shop versus at home...', 'brake pad replacement');
console.log(Math.round(r.titlePx), r.titleShown, r.issues);
```

```
node serpmeta/cli.js "My page title" "My meta description" "main keyword"
```

| Check | Target |
|---|---|
| Title width | up to about 580px |
| Title length | 30-60 characters |
| Description width | up to about 920px |
| Description length | at least 70 characters |
| Keyword | in the first half of the title and in the description |
| Repeated words | none used 3+ times |

Widths are estimates from Arial metrics; Google can still rewrite a title.

## Related

- Browser version, nothing to install: [Title tag and meta description checker](https://qordjr2037-ctrl.github.io/web-launch-toolkit/title-meta-checker/)
- Other free tools: [Web Launch Toolkit](https://qordjr2037-ctrl.github.io/web-launch-toolkit/)
- Paid SEO and launch guides we think are worth a look: [Gumroad picks](https://qordjr2037-ctrl.github.io/web-launch-toolkit/gumroad-picks/) (affiliate links: we earn a commission if you buy, at no extra cost to you)

MIT licence.
