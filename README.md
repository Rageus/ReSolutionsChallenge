# RE Partners Challenge

Full-stack app with a **Next.js** frontend and **Go** backend (AWS Lambda or local Docker).

## Prerequisites

- **Node.js** and **npm** — [Download for Windows](https://nodejs.org/en/download/)
- **Go** `1.25.0` — [Download for Windows](https://go.dev/dl/)
- **Docker Desktop** — needed for the local backend and for running integration tests — [Download for Windows](https://www.docker.com/products/docker-desktop/)

## How to run the website with the AWS backend

The easiest way to run the backend is by using the AWS cloud backend.

1. Install frontend dependencies and run:

   ```bash
   cd frontend
   npm install
   npm run aws
   ```

2. Open [http://localhost:3000](http://localhost:3000) in your favorite browser.

That should be it.

**Note:** Pack sizes are shared across all users. If several people use the app at the same time, you may see packs other than these defaults:

- 250
- 500
- 1000
- 2000
- 5000

## How to run the website with the local backend

Alternatively, the backend can also be run locally using Docker Compose.

**Important:** You need two terminals open at the same time.

1. In terminal 1, start Docker Compose:

   ```bash
   cd backend
   docker compose up --build
   ```

2. In terminal 2, install and run the frontend:

   ```bash
   cd frontend
   npm install
   npm run dev
   ```

3. Open [http://localhost:3000](http://localhost:3000).

That should be it.

**Note:** The Docker containers do not use a volume, so any data stored in them is lost when you remove the containers.

**Note:** You can inspect the local database at [http://localhost:8011](http://localhost:8011) while the container is running.

## How to run integration tests

To run the integration tests, you again need two terminals.

1. In terminal 1, start Docker Compose as in the local setup:

   ```bash
   cd backend
   docker compose up --build
   ```

2. In terminal 2, run the tests:

   ```bash
   cd backend/src/handler
   go test -v .
   ```

**Note:** Even though Docker Compose is used, the tests do not send requests to the Dockerized backend endpoint. Docker Compose is only used here to run the database, so test runs stay fast and tooling such as code coverage works as usual.

## Where to find what?

The **AWS CDK** app lives under [`backend/cdk/`](backend/cdk/): the stack is defined in [`backend/cdk/lib/rageus-job-re-partners-stack.ts`](backend/cdk/lib/rageus-job-re-partners-stack.ts), and the CDK entry point is [`backend/cdk/bin/cdk.ts`](backend/cdk/bin/cdk.ts).

**Integration tests** for the handler are in [`backend/src/handler/integration_test.go`](backend/src/handler/integration_test.go) (run from `backend/src/handler` as in [How to run integration tests](#how-to-run-integration-tests)).

**Go backend** source (handler, storage, local setup) is under [`backend/src/`](backend/src/). The backend is mostly manually written, with a few exceptions.

The **Next.js** home page is [`frontend/app/page.tsx`](frontend/app/page.tsx).
The frontend is mostly AI generated.

## Troubleshooting

### Running tests gives: compile: version "go1.24.4" does not match go tool version "go1.25.0"

1. Check your Go version:

   ```bash
   go version
   ```

2. If the version does not include `go1.25.0`, reinstall Go with the correct version.

3. If the version includes `go1.25.0` and the issue persists, restart your PC or try a different IDE.