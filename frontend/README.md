# Tepu frontend

The web interface of Tepu, with Next.js. Only its server calls the Go backend, at `TEPU_API_URL`.

From the root of the repository, with Floci and the backend running:

```shell
. .\env.ps1
npm --prefix frontend ci
npm --prefix frontend run dev
```

Open `http://127.0.0.1:3000`.

The checks need neither Docker nor the backend:

```shell
npm --prefix frontend run lint
npm --prefix frontend test
npm --prefix frontend run build
```

What each screen does is in the [spec](../specs/001-static-site-ui/spec.md).
