# Replay a failing test

Reproduce a Waterworks failure and find the tick where the player missed a fuse.

## Run a scenario {#test}

A scenario is a JSON file of actions and checks. The runner replays it without a window and reports the result as JSON. From the directory containing the [Waterworks checkout](https://trogonengine.github.io/docs/tutorials/waterworks/), run the suite or choose one scenario.

```sh
cd waterworks
export CGO_ENABLED=0
go run ./cmd/playtest                                  # every scenario
go run ./cmd/playtest -scenario slice -seeds 1-8,42    # one, with several seeds
go run ./cmd/playtest -scenario maps -check-faults     # does the test notice a broken step?
```

## Reproduce a failure {#reproduce}

Run these commands separately in `waterworks`. The first uses `-fault` to break a step on purpose. It writes `failure.json` and exits with status 1. The second should return zero and print `"reproduced":true` in the JSON result.

```sh
go run ./cmd/playtest -scenario slice -fault -report failure.json
```

```sh
go run ./cmd/playtest -reproduce failure.json
```

The bundle holds the scenario, the level and the first mismatch. It leaves out credentials and home paths. Copy it to another checkout and run the second command there to compare results.

## Find the first changed tick {#baseline}

A failed check can come long after the mistake. Compare the route that leaves a fuse behind with the passing `slice` route.

```sh
go run ./cmd/playtest -scenario testdata/lab/slice-without-fuse.json -baseline slice
```

## Interpret the result {#ticks}

This run is also expected to fail. The pumps fail at tick 729. The first difference is at tick 529, when the player waits instead of picking up the fuse. The [playtest command guide](https://github.com/TrogonEngine/waterworks/tree/main/cmd/playtest) explains the output fields and how to save the comparison.

For your own game, write the parser and the simulator of a [`playtest.Suite`](https://github.com/TrogonEngine/trogon/blob/main/testing/playtest/GUIDE.md#run-a-scenario).
