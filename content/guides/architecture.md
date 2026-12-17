# How the engine works

Follow a frame from your app through plugins, worlds and simulation ticks.

## Start with an app {#structure}

{{stack}}

- **An app is a list of plugins.** Physics, rendering and your own rules are all plugins. Each one says what it provides and what it needs, and the app starts them in the right order.
- **The world holds entities.** An entity has a stable ID and components, such as a transform, a collider or a light. Scenes are JSON files of entities.

## Advance the simulation

- **Rules run in ticks.** The default is 60 ticks per second, independent of the frame rate. Set `FrameConfig.TickRate` to change it. The same inputs give the same state after each tick, which is what makes replays and tests possible.
- **Systems declare what they touch.** When two systems write the same component, you say which runs first. If you don't, the app refuses to start.

## Connect modules

Physics and Render share types through `core/contracts`. Neither imports the other, so a game can leave out or replace either one.

Try [running a system on a fixed clock](https://trogonengine.github.io/docs/guides/plugins/) or [find the package you need](https://trogonengine.github.io/docs/guides/modules/).
