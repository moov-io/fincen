
<!-- generated-from:ef7371e0e20e360edd7491bf720684da84d7821aa9bf02f8f6bc2e0bda7fae46 DO NOT REMOVE, DO UPDATE -->

# Contributing

Wow, we really appreciate that you even looked at this section! We are trying to make the world's best atomic building blocks for financial services that accelerate innovation in banking and we need your help!

You only have a fresh set of eyes once! The easiest way to contribute is to give feedback on the documentation that you are reading right now. This can be as simple as sending a message to our Google Group with your feedback or updating the markdown in this documentation and issuing a pull request.

Stability is the hallmark of any good software. If you find an edge case that isn't handled please open an GitHub issue with the example data so that we can make our software more robust for everyone. We also welcome pull requests if you want to get your hands dirty.

Have a use case that we don't handle; or handle well! Start the discussion on our Google Group or open a GitHub Issue. We want to make the project meet the needs of the community and keeps you using our code.

We use GitHub to manage reviews of pull requests.

* If you have a trivial fix or improvement, go ahead and create a pull request, addressing (with `@...`) one or more of the maintainers (see [AUTHORS.md](AUTHORS.md)) in the description of the pull request.

* If you plan to do something more involved, first propose your ideas in a Github issue. This will avoid unnecessary work and surely give you and us a good deal of inspiration.

* Relevant coding style guidelines are the [Go Code Review Comments](https://code.google.com/p/go-wiki/wiki/CodeReviewComments) and the _Formatting and style_ section of Peter Bourgon's [Go: Best Practices for Production Environments](http://peter.bourgon.org/go-in-production/#formatting-and-style).

* When in doubt follow the [Go Proverbs](https://go-proverbs.github.io/)

* Checkout this [Overview of Go Tooling](https://www.alexedwards.net/blog/an-overview-of-go-tooling) by Alex Edwards

## Getting the code

Before starting please make sure you have Go setup and can build our projects from source.

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.26 or newer. See [Golang's install instructions](https://golang.org/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/fincen/releases/latest) as well. We highly recommend you use a tagged release for production.

You can pull a working repository of our code code with git:

```
$ midir -p $GOPATH/src/github.com/moov-io/
$ cd $GOPATH/src/github.com/moov-io/
$ git clone git@github.com:moov-io/fincen.git
```

We recommend using additional git remote's for pushing/pulling code. This allows you to use the same repository for submitting patches as tracking our code.

First, [Fork our project](https://github.com/moov-io/fincen) somewhere and after that's done add the remote:

```
$ cd $GOPATH/src/github.com/moov-io/fincen # Whereever this project's source code is

$ git remote add $user git@github.com:$user/fincen.git # After

$ git fetch $user
```

Now, feel free to branch and push (`git push $user $branch`) to your remote and send us Pull Requests!

## Running the tests

Run the unit tests with:

```
$ go test ./...
```

The tests that validate the samples and the example output against the official FinCEN batch schemas are part of `go test ./...`. Some of these tests also use `xmllint` when it is installed.

Run the integration tests with Docker:

```
$ make test-integration
```

This command builds the Docker image `moov/fincen:dev` from your checkout, starts it with `test/integration/docker-compose.yml`, and runs the tests in `test/integration` against the server on `127.0.0.1` ports 8206 and 8207. The tests send each file in `data/samples` to `/validator`, and each `*_batch.xml` file to `/reformat`. Stop the server with `make clean-integration`. To test a server at a different address, set `FINCEN_URL` and `FINCEN_ADMIN_URL` and run `go test -tags integration -count=1 ./test/integration/`.

## Secure Coding

Please read over the [Web Application Secure Coding Practices](https://github.com/OWASP/Go-SCP) for Go.

## Pull Requests

A good quality PR will have the following characteristics:

* It will be a complete piece of work that adds value in some way.
* It will have a title that reflects the work within, and a summary that helps to understand the context of the change.
* There will be well written commit messages, with well crafted commits that tell the story of the development of this work.
* Ideally it will be small and easy to understand. Single commit PRs are usually easy to submit, review, and merge.
* The code contained within will meet the best practices set by the team wherever possible.
* The code is able to be merged.
* A PR does not end at submission though. A code change is not made until it is merged and used in production.

A good PR should be able to flow through a peer review system easily and quickly.

Our Build pipeline utilizes [Github Actions](https://github.com/moov-io/fincen/actions) to enforce many tools that you should add to your editor before issuing a pull request.
