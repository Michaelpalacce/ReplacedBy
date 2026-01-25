# ReplacedBy

A simple project that is intended to track people and their stories about getting replaced by AI, Automation, Robots, etc.

## Env Variables

These are the required environment variables. Fill them in as needed.
```env
export MYSQL_USER=user
export MYSQL_PASSWORD=password
export MYSQL_ROOT_PASSWORD=password
export MYSQL_DATABASE=app
export MYSQL_HOSTNAME=0.0.0.0
export MYSQL_PORT=3306
export PORT=8080
export ENV="dev" # or `prod`
```

# Backend

## Run server

```sh
go run main.go
```

# Frontend

## Recommended Browser Setup

- Chromium-based browsers (Chrome, Edge, Brave, etc.):
  - [Vue.js devtools](https://chromewebstore.google.com/detail/vuejs-devtools/nhdogjmejiglipccpnnnanhbledajbpd)
  - [Turn on Custom Object Formatter in Chrome DevTools](http://bit.ly/object-formatters)

## Customize configuration

See [Vite Configuration Reference](https://vite.dev/config/).

## Project Setup

```sh
npm install
```

### Compile and Hot-Reload for Development

```sh
npm run dev
```

### Type-Check, Compile and Minify for Production

```sh
npm run build
```

### Lint with [ESLint](https://eslint.org/)

```sh
npm run lint
```
