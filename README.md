# Wild Workouts

Wild Workouts is an example project that we created to show how to build Go applications that are **easy to develop, maintain, and fun to work with, especially in the long term!**

No application is perfect from the beginning. With over a dozen coming articles, we will uncover what issues you can find in the current implementation. We will also show how to fix these issues and achieve clean implementation by refactoring.

### About this fork

This is a starting point for learning from the articles below, without Google Cloud.
It behaves like the original `v2.0`, but uses:

- Postgres with [sqlc](https://sqlc.dev/) instead of Firestore, with a separate schema for each service
- a login endpoint and JWT instead of Firebase Authentication
- Docker Compose only, without Terraform and Cloud Run

Business logic in the handlers is left messy on purpose. Refactoring it is the exercise!

Articles 1, 2 and 4 describe the original Google Cloud setup, which is not a part of this fork.

### Articles

1. [**Too modern Go application? Building a serverless application with Google Cloud Run and Firebase**](https://threedots.tech/post/serverless-cloud-run-firebase-modern-go-application/?utm_source=github.com)
2. [**A complete Terraform setup of a serverless application on Google Cloud Run and Firebase**](https://threedots.tech/post/complete-setup-of-serverless-application/?utm_source=github.com)
3. [**Robust gRPC communication on Google Cloud Run (but not only!)**](https://threedots.tech/post/robust-grpc-google-cloud-run/?utm_source=github.com)
4. [**You should not build your own authentication. Let Firebase do it for you.**](https://threedots.tech/post/firebase-cloud-run-authentication/?utm_source=github.com)
5. [**Business Applications in Go: Things to know about DRY**](https://threedots.tech/post/things-to-know-about-dry/?utm_source=github.com)
6. *More articles are on the way!*

### Directories

- [api](api/) OpenAPI and gRPC definitions
- [docker](docker/) Dockerfiles
- [internal](internal/) application code
- [scripts](scripts/) development scripts
- [web](web/) - frontend JavaScript code

### Running locally

```
> docker compose up

# ...

web_1             |  INFO  Starting development server...
web_1             |  DONE  Compiled successfully in 6315ms11:18:26 AM
web_1             |
web_1             |
web_1             |   App running at:
web_1             |   - Local:   http://localhost:8080/
web_1             |
web_1             |   It seems you are running Vue CLI inside a container.
web_1             |   Access the dev server via http://localhost:<your container's external mapped port>/
web_1             |
web_1             |   Note that the development build is not optimized.
web_1             |   To create a production build, run yarn build.
```

Open http://localhost:8080/ and log in with one of the accounts (the password is always `123456`):

- `trainer@threedots.tech`
- `attendee@threedots.tech`
- `attendee2@threedots.tech`

### Development

- `make sqlc` generates Go code from `internal/*/sql/queries.sql`
- `make openapi` generates HTTP servers and JavaScript clients from `api/openapi`

The database schema is in `internal/*/sql/schema.sql`. It is loaded only when the database is empty,
so after changing it recreate the database with `docker compose down -v` (this deletes all local data).

### Screenshots

![Wild Workouts login](https://threedots.tech/media/serverless-cloud-run-firebase-modern-go-app/login.png "Logo Title Text 1")
![Wild Workouts trainer's schedule](https://threedots.tech/media/serverless-cloud-run-firebase-modern-go-app/schedule.png "Logo Title Text 1")
![Wild Workouts schedule training](https://threedots.tech/media/serverless-cloud-run-firebase-modern-go-app/new-training.png "Logo Title Text 1")
