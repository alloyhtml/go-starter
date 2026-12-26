# Go starter with Alloy CSS

A small task list in Go, using only the standard library (`net/http` and `html/template`), styled with [Alloy CSS](https://alloyhtml.com).

There's no JavaScript and no build step. The "New task" dialog is a `<dialog>`, each row's menu is a popover, and every action is a plain form post, so it all works with JavaScript turned off.

A walkthrough of what's in here: [alloyhtml.com/articles/go-html-template-css](https://alloyhtml.com/articles/go-html-template-css/).

## Run it

```
go run .
```

Then open http://localhost:8080. Set `PORT` to use another port. Tasks live in memory, so a restart starts over.

## What's where

| File | What it holds |
|---|---|
| `main.go` | The routes: list, add, mark done, delete |
| `templates/layout.html` | The page shell, with the three stylesheet links |
| `templates/index.html` | The list, the row menus and the dialog |

## Using Alloy CSS in your own app

Add these to your layout's `<head>`:

```html
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@alloyhtml/css@1/dist/alloy.min.css">
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@alloyhtml/css@1/dist/fonts/fonts.css">
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@alloyhtml/css@1/dist/themes/dark.min.css" media="(prefers-color-scheme: dark)">
```

Every class is in the [docs](https://alloyhtml.com/docs). If an AI writes your pages, point it at [alloyhtml.com/llms.txt](https://alloyhtml.com/llms.txt), and check what it wrote with:

```
npx @alloyhtml/css check templates/
```

## License

MIT
