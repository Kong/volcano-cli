# Changelog

## [0.85.1](https://github.com/Kong/volcano-cli/compare/v0.85.0...v0.85.1) (2026-12-08)


### Bug Fixes

* **functions:** deploy directory functions whose entry is index.mjs or index.cjs (VOL-1305) ([#510](https://github.com/Kong/volcano-cli/issues/510)) ([6fbce25](https://github.com/Kong/volcano-cli/commit/6fbce252764e6a93f636da66c58183962d55c6c2))

## [0.85.0](https://github.com/Kong/volcano-cli/compare/v0.84.1...v0.85.0) (2026-12-02)


### Features

* **git:** deploy the production branch head on demand (VOL-1304) ([#508](https://github.com/Kong/volcano-cli/issues/508)) ([d633f11](https://github.com/Kong/volcano-cli/commit/d633f11d06591fd86349cfd7d3380b9224797158))

## [0.84.1](https://github.com/Kong/volcano-cli/compare/v0.84.0...v0.84.1) (2026-11-20)


### Bug Fixes

* **lavaflow:** show the covering pull request state ([#501](https://github.com/Kong/volcano-cli/issues/501)) ([bd87ac3](https://github.com/Kong/volcano-cli/commit/bd87ac384fdd123f64a12ec9182c2ace6a30024f))

## [0.84.0](https://github.com/Kong/volcano-cli/compare/v0.83.1...v0.84.0) (2026-11-18)


### Features

* **lavaflow:** report pull request delivery in the CLI ([#499](https://github.com/Kong/volcano-cli/issues/499)) ([e94260c](https://github.com/Kong/volcano-cli/commit/e94260c6bb8fc333d91c75f6ed0e2d948de24bce))

## [0.83.1](https://github.com/Kong/volcano-cli/compare/v0.83.0...v0.83.1) (2026-11-17)


### Bug Fixes

* **lavaflow:** explain required approval waits ([#497](https://github.com/Kong/volcano-cli/issues/497)) ([7b601bd](https://github.com/Kong/volcano-cli/commit/7b601bdb050bdab4b49a5dce15335257baa45b2b))

## [0.83.0](https://github.com/Kong/volcano-cli/compare/v0.82.0...v0.83.0) (2026-11-15)


### Features

* **auth:** read the token from a file descriptor and print grant error codes ([#479](https://github.com/Kong/volcano-cli/issues/479)) ([ef6768a](https://github.com/Kong/volcano-cli/commit/ef6768af28801c1b8c2e675ce696a63f8f967098))

## [0.82.0](https://github.com/Kong/volcano-cli/compare/v0.81.0...v0.82.0) (2026-11-15)


### Features

* **functions:** invoke with a delegated grant, not a service key ([#477](https://github.com/Kong/volcano-cli/issues/477)) ([c4fa69e](https://github.com/Kong/volcano-cli/commit/c4fa69e95f33fb0326f627f00af6f5228f2953d9))

## [0.81.0](https://github.com/Kong/volcano-cli/compare/v0.80.0...v0.81.0) (2026-11-15)


### Features

* **auth:** treat pg- delegated grants as project-bound ([#476](https://github.com/Kong/volcano-cli/issues/476)) ([4a9370c](https://github.com/Kong/volcano-cli/commit/4a9370c5869c57b8856a280a7e64e9deeed52546))

## [0.80.0](https://github.com/Kong/volcano-cli/compare/v0.79.0...v0.80.0) (2026-11-13)


### Features

* **git:** turn applying database migrations on push on or off ([#490](https://github.com/Kong/volcano-cli/issues/490)) ([65b50e7](https://github.com/Kong/volcano-cli/commit/65b50e71e5c54fa59351ad0dc9f502d16e9cade5))

## [0.79.0](https://github.com/Kong/volcano-cli/compare/v0.78.0...v0.79.0) (2026-11-13)


### Features

* **databases:** apply migrations in tracked runs ([#365](https://github.com/Kong/volcano-cli/issues/365)) ([b46711d](https://github.com/Kong/volcano-cli/commit/b46711dece56ce70a7e2d14057a845b3acff4f68))

## [0.78.0](https://github.com/Kong/volcano-cli/compare/v0.77.0...v0.78.0) (2026-11-13)


### Features

* **lavaflow:** show the source of a run's issue ([#480](https://github.com/Kong/volcano-cli/issues/480)) ([db53521](https://github.com/Kong/volcano-cli/commit/db5352133714eb817524bc4013ee7da454dcdbb2))

## [0.77.0](https://github.com/Kong/volcano-cli/compare/v0.76.0...v0.77.0) (2026-11-12)


### Features

* **lavaflow:** remove the custom context and system prompt flags ([#481](https://github.com/Kong/volcano-cli/issues/481)) ([fd0628c](https://github.com/Kong/volcano-cli/commit/fd0628c4606491df2e1d1ba866066dd88abceb14))


### Bug Fixes

* **lavaflow:** save settings with PATCH ([#483](https://github.com/Kong/volcano-cli/issues/483)) ([9abb357](https://github.com/Kong/volcano-cli/commit/9abb357ab3a203887aeffaef77768ea65278d863))

## [0.76.0](https://github.com/Kong/volcano-cli/compare/v0.75.3...v0.76.0) (2026-11-11)


### Features

* **cli:** add --project to every volcano cloud command ([#474](https://github.com/Kong/volcano-cli/issues/474)) ([a7e498e](https://github.com/Kong/volcano-cli/commit/a7e498eb58ba3e8bb07ef8cf7e988ef9092567c2))
* **functions:** deploy TypeScript function handlers ([#428](https://github.com/Kong/volcano-cli/issues/428)) ([ddabc5e](https://github.com/Kong/volcano-cli/commit/ddabc5eda991d526616e0867db1eb87455a56d8c))

## [0.75.3](https://github.com/Kong/volcano-cli/compare/v0.75.2...v0.75.3) (2026-11-10)


### Bug Fixes

* **localmode:** serve HTTP-mode functions on *.functions.localhost ([#467](https://github.com/Kong/volcano-cli/issues/467)) ([378ebcb](https://github.com/Kong/volcano-cli/commit/378ebcbae8b032aedfb70716e4f05a6230413df0))

## [0.75.2](https://github.com/Kong/volcano-cli/compare/v0.75.1...v0.75.2) (2026-11-09)


### Bug Fixes

* **deploy:** say the config step applies declared visibility instead of pointing at config deploy ([#469](https://github.com/Kong/volcano-cli/issues/469)) ([3687ef0](https://github.com/Kong/volcano-cli/commit/3687ef0ebe1273b592ffce40b8e570357a156309))

## [0.75.1](https://github.com/Kong/volcano-cli/compare/v0.75.0...v0.75.1) (2026-11-09)


### Bug Fixes

* **localmode:** check for the Docker Compose plugin before start and restart ([#407](https://github.com/Kong/volcano-cli/issues/407)) ([21f9db8](https://github.com/Kong/volcano-cli/commit/21f9db8e936db6b92681458fb5096f849256a931))

## [0.75.0](https://github.com/Kong/volcano-cli/compare/v0.74.0...v0.75.0) (2026-11-07)


### Features

* **share:** volcano share and volcano fork on the /shares and /forks API ([#355](https://github.com/Kong/volcano-cli/issues/355)) ([6d65c70](https://github.com/Kong/volcano-cli/commit/6d65c70fe25a18c8d830fa810ce913252dd1e871))

## [0.74.0](https://github.com/Kong/volcano-cli/compare/v0.73.0...v0.74.0) (2026-11-07)


### Features

* **lavaflow:** say why a fix's review stopped and whether its tests ran ([#460](https://github.com/Kong/volcano-cli/issues/460)) ([65ed9e0](https://github.com/Kong/volcano-cli/commit/65ed9e0b5bffba4b49517c3453463d9735ee603b))

## [0.73.0](https://github.com/Kong/volcano-cli/compare/v0.72.2...v0.73.0) (2026-11-06)


### Features

* **deployments:** show the commit a deployment reported ([#456](https://github.com/Kong/volcano-cli/issues/456)) ([1d5cd0c](https://github.com/Kong/volcano-cli/commit/1d5cd0c7b24c7c072f9bfd5d24291021caffce6f))

## [0.72.2](https://github.com/Kong/volcano-cli/compare/v0.72.1...v0.72.2) (2026-11-06)


### Bug Fixes

* **config:** align manifest priority and explicit frontend clearing ([#445](https://github.com/Kong/volcano-cli/issues/445)) ([a1e58a3](https://github.com/Kong/volcano-cli/commit/a1e58a3f16e9028e79992ba5b0983073a82931a2))

## [0.72.1](https://github.com/Kong/volcano-cli/compare/v0.72.0...v0.72.1) (2026-11-06)


### Bug Fixes

* **lavaflow:** say a project token can't start a run ([#451](https://github.com/Kong/volcano-cli/issues/451)) ([53bb804](https://github.com/Kong/volcano-cli/commit/53bb804a60df5535695c9ed40db88d6d518e5729))

## [0.72.0](https://github.com/Kong/volcano-cli/compare/v0.71.0...v0.72.0) (2026-11-06)


### Features

* **lavaflow:** start a LavaFlow run for an issue ([#439](https://github.com/Kong/volcano-cli/issues/439)) ([8ed7377](https://github.com/Kong/volcano-cli/commit/8ed7377cd09aa45edf800e3710aa7239a3b02b81))

## [0.71.0](https://github.com/Kong/volcano-cli/compare/v0.70.0...v0.71.0) (2026-11-05)


### Features

* **lavaflow:** show the commit a run read the code at ([#448](https://github.com/Kong/volcano-cli/issues/448)) ([f42aabc](https://github.com/Kong/volcano-cli/commit/f42aabc97e6383938824cf67b1b419c48927ed36))

## [0.70.0](https://github.com/Kong/volcano-cli/compare/v0.69.0...v0.70.0) (2026-11-05)


### Features

* **deploy:** report the source commit for clean function deploys ([#443](https://github.com/Kong/volcano-cli/issues/443)) ([9bdaa2a](https://github.com/Kong/volcano-cli/commit/9bdaa2a07cbf606c6ed518c9a35c87bbf7047d81))

## [0.69.0](https://github.com/Kong/volcano-cli/compare/v0.68.0...v0.69.0) (2026-11-05)


### Features

* **lavaflow:** let the owner allow ungated workflows, after a warning ([#403](https://github.com/Kong/volcano-cli/issues/403)) ([c6c0222](https://github.com/Kong/volcano-cli/commit/c6c0222af5b6ad977eb0c3301cce72d3655ea0dd))

## [0.68.0](https://github.com/Kong/volcano-cli/compare/v0.67.0...v0.68.0) (2026-11-05)


### Features

* **lavaflow:** show what happened to a run's fix ([#438](https://github.com/Kong/volcano-cli/issues/438)) ([e19cf5f](https://github.com/Kong/volcano-cli/commit/e19cf5f8ac53f4bd30237f2ff918710718af8668))


### Bug Fixes

* **lavaflow:** say merging is paused at autonomy merge, and show it in settings ([#436](https://github.com/Kong/volcano-cli/issues/436)) ([788a4cf](https://github.com/Kong/volcano-cli/commit/788a4cf906a5740a26f3271be0cdeac730f580de))

## [0.67.0](https://github.com/Kong/volcano-cli/compare/v0.66.1...v0.67.0) (2026-11-05)


### Features

* **config:** accept auth.cors.allow_frontend_previews in project manifests ([#431](https://github.com/Kong/volcano-cli/issues/431)) ([c0b66d1](https://github.com/Kong/volcano-cli/commit/c0b66d13a66de30e3c048ffcd4a0c4187009e304))

## [0.66.1](https://github.com/Kong/volcano-cli/compare/v0.66.0...v0.66.1) (2026-11-05)


### Bug Fixes

* **lavaflow:** read person_required for an owner who can't push, and vendor the merged settings contract ([#423](https://github.com/Kong/volcano-cli/issues/423)) ([89c6e28](https://github.com/Kong/volcano-cli/commit/89c6e286c17d2ef13cb97bcc6aa7cc0c90e28d4f))

## [0.66.0](https://github.com/Kong/volcano-cli/compare/v0.65.1...v0.66.0) (2026-11-04)


### Features

* **lavaflow:** say merging isn't available before asking to turn it on ([#417](https://github.com/Kong/volcano-cli/issues/417)) ([ba4cc10](https://github.com/Kong/volcano-cli/commit/ba4cc10298e904d11242cdd4e8cb15ec7d1b34ec))

## [0.65.1](https://github.com/Kong/volcano-cli/compare/v0.65.0...v0.65.1) (2026-11-04)


### Bug Fixes

* **lavaflow:** say a held fix is yours to merge only while its pull request is open ([#414](https://github.com/Kong/volcano-cli/issues/414)) ([05a88f7](https://github.com/Kong/volcano-cli/commit/05a88f7c5d69fae2be04f952b19a8de2ff65be85))

## [0.65.0](https://github.com/Kong/volcano-cli/compare/v0.64.0...v0.65.0) (2026-11-04)


### Features

* **lavaflow:** show whether merge is available in lavaflow status ([#413](https://github.com/Kong/volcano-cli/issues/413)) ([58f20a3](https://github.com/Kong/volcano-cli/commit/58f20a31e5c7f708937d9873c46faf81cdb2673f))

## [0.64.0](https://github.com/Kong/volcano-cli/compare/v0.63.0...v0.64.0) (2026-11-04)


### Features

* **config:** refuse a lavaflow section in the project configuration ([#399](https://github.com/Kong/volcano-cli/issues/399)) ([9dc50e4](https://github.com/Kong/volcano-cli/commit/9dc50e45d34cb5d5c341704ca41350b665583fa6))

## [0.63.0](https://github.com/Kong/volcano-cli/compare/v0.62.0...v0.63.0) (2026-11-03)


### Features

* **auth:** name the signed-in account after browser login and signup ([#400](https://github.com/Kong/volcano-cli/issues/400)) ([a6c9807](https://github.com/Kong/volcano-cli/commit/a6c980753a55da17154ba0dc7b0fc0cef13e79b9))

## [0.62.0](https://github.com/Kong/volcano-cli/compare/v0.61.1...v0.62.0) (2026-11-03)


### Features

* **lavaflow:** merge fixes at autonomy merge, and say why a fix is held ([#402](https://github.com/Kong/volcano-cli/issues/402)) ([ef56147](https://github.com/Kong/volcano-cli/commit/ef56147e383855de138dad0b00eeda7824fcaaa4))

## [0.61.1](https://github.com/Kong/volcano-cli/compare/v0.61.0...v0.61.1) (2026-11-03)


### Bug Fixes

* **deploy:** apply schedulers after their functions finish deploying ([#401](https://github.com/Kong/volcano-cli/issues/401)) ([7e3ca9e](https://github.com/Kong/volcano-cli/commit/7e3ca9e340c9283e4b0e7f93849c2119322b295f))

## [0.61.0](https://github.com/Kong/volcano-cli/compare/v0.60.0...v0.61.0) (2026-11-03)


### Features

* **lavaflow:** manage LavaFlow's settings and follow its stats, resources and runs with `volcano cloud lavaflow`, which replaces the `volcano lavaflow` commands that 0.60.0 removed ([#398](https://github.com/Kong/volcano-cli/issues/398)) ([a9dd456](https://github.com/Kong/volcano-cli/commit/a9dd456867c74b997be79fc8def9d6b563d3dce5))

## [0.60.0](https://github.com/Kong/volcano-cli/compare/v0.59.0...v0.60.0) (2026-11-02)


### ⚠ BREAKING CHANGES

* **lavaflow:** The `volcano lavaflow` commands are removed.

### Features

* **databases:** list regions and versions, and resize ([#394](https://github.com/Kong/volcano-cli/issues/394)) ([02980ab](https://github.com/Kong/volcano-cli/commit/02980abe65cf39a5872766bae0cdeac80355eb78))
* **deployments:** list, show and summarize project deployments ([#393](https://github.com/Kong/volcano-cli/issues/393)) ([c9b729d](https://github.com/Kong/volcano-cli/commit/c9b729dd8bcd57f73838faf0cd95fa967823ae5b))
* **git:** export a project's source and list connectable repositories ([#391](https://github.com/Kong/volcano-cli/issues/391)) ([2ede8ef](https://github.com/Kong/volcano-cli/commit/2ede8efdf134a080f15ad154476be051beeeda0d))
* **lavaflow:** remove the volcano lavaflow commands ([394006b](https://github.com/Kong/volcano-cli/commit/394006bb98f99bea925ac6a2d2aa939a48ca0ad8))
* **logs:** search, tail and count project logs with filters ([#392](https://github.com/Kong/volcano-cli/issues/392)) ([26518b1](https://github.com/Kong/volcano-cli/commit/26518b1297c80912e19793ea8393a292fe6da979))
* **variables:** save variables as not shared with --shared=false or a manifest entry's shared ([#373](https://github.com/Kong/volcano-cli/issues/373)) ([071a097](https://github.com/Kong/volcano-cli/commit/071a097b4ba59ff90830c2ebdfb2fb64307cc2b9))


### Bug Fixes

* **auth:** only default signup email to a usable git email ([#334](https://github.com/Kong/volcano-cli/issues/334)) ([6e7207c](https://github.com/Kong/volcano-cli/commit/6e7207c5515a63d8527f12dfc7061e29033dbd3f))
* **config:** accept the managed-page appearance and page types the server exports ([#390](https://github.com/Kong/volcano-cli/issues/390)) ([4478453](https://github.com/Kong/volcano-cli/commit/44784536193ec4dae8aa6bf742d48206ee465297))
* **git:** name what is missing instead of pointing at the dashboard ([#396](https://github.com/Kong/volcano-cli/issues/396)) ([3c1c4f2](https://github.com/Kong/volcano-cli/commit/3c1c4f22b3057c9f45f0f3bde84c867731adfc8e))
* **npm:** pass the descriptors an argument names through to the binary ([#374](https://github.com/Kong/volcano-cli/issues/374)) ([35211d4](https://github.com/Kong/volcano-cli/commit/35211d4cf89c27f4f1b65394786e7de5e7734cc0))
* **projects:** suggest projects create when the account has none ([#395](https://github.com/Kong/volcano-cli/issues/395)) ([1effa85](https://github.com/Kong/volcano-cli/commit/1effa8556c61c365824865b3acbb57c2bd3ea7b8))

## [0.59.0](https://github.com/Kong/volcano-cli/compare/v0.58.0...v0.59.0) (2026-10-29)


### Features

* **git:** turn auto-deploy and functions on or off, and pin the production branch ([#370](https://github.com/Kong/volcano-cli/issues/370)) ([fa09a88](https://github.com/Kong/volcano-cli/commit/fa09a88ca0fbf92b973e724578e6c6bffd984767))

## [0.58.0](https://github.com/Kong/volcano-cli/compare/v0.57.0...v0.58.0) (2026-10-29)


### Features

* **git:** choose the frontend a push deploys, and say how when none is ([#366](https://github.com/Kong/volcano-cli/issues/366)) ([0496318](https://github.com/Kong/volcano-cli/commit/049631886761098ce00c6bbc2ea7b7e62f10083b))

## [0.57.0](https://github.com/Kong/volcano-cli/compare/v0.56.0...v0.57.0) (2026-10-29)


### Features

* **frontends:** preview commands with promotion and rollback ([#345](https://github.com/Kong/volcano-cli/issues/345)) ([9103964](https://github.com/Kong/volcano-cli/commit/9103964cd209a5a9e3de821627622df6b25444fc))

## [0.56.0](https://github.com/Kong/volcano-cli/compare/v0.55.0...v0.56.0) (2026-10-29)


### Features

* **lavaflow:** explain held fixes and word lavaflow_disabled for a deleting project ([#363](https://github.com/Kong/volcano-cli/issues/363)) ([366c9ef](https://github.com/Kong/volcano-cli/commit/366c9efd6777fcdd4b5c0da2f948e2c860a780c9))

## [0.55.0](https://github.com/Kong/volcano-cli/compare/v0.54.0...v0.55.0) (2026-10-28)


### Features

* **durable:** answer durable callbacks with their token ([#337](https://github.com/Kong/volcano-cli/issues/337)) ([886f5c4](https://github.com/Kong/volcano-cli/commit/886f5c48da80e16078cfceb7dce645bb20afd3f4))

## [0.54.0](https://github.com/Kong/volcano-cli/compare/v0.53.0...v0.54.0) (2026-10-28)


### Features

* **deploy:** report the source commit with cloud deploys ([#339](https://github.com/Kong/volcano-cli/issues/339)) ([2ab4f3a](https://github.com/Kong/volcano-cli/commit/2ab4f3a7699e317db01e427d18762ec8347b9b20))

## [0.53.0](https://github.com/Kong/volcano-cli/compare/v0.52.2...v0.53.0) (2026-10-28)


### Features

* **lavaflow:** say when LavaFlow is paused because the repository changed ([#342](https://github.com/Kong/volcano-cli/issues/342)) ([d63d8aa](https://github.com/Kong/volcano-cli/commit/d63d8aa5861c32076ccffdfb569e386892bf2541))

## [0.52.2](https://github.com/Kong/volcano-cli/compare/v0.52.1...v0.52.2) (2026-10-27)


### Bug Fixes

* **lavaflow:** separate the enable note's two clauses with a comma ([#352](https://github.com/Kong/volcano-cli/issues/352)) ([80c4f87](https://github.com/Kong/volcano-cli/commit/80c4f87cfffef97e71ffe2ea3c8aa9bf6fa86ac7))

## [0.52.1](https://github.com/Kong/volcano-cli/compare/v0.52.0...v0.52.1) (2026-10-27)


### Bug Fixes

* **lavaflow:** say LavaFlow is in preview and needs SUPERAGENT ([#350](https://github.com/Kong/volcano-cli/issues/350)) ([c5a7dde](https://github.com/Kong/volcano-cli/commit/c5a7dde1ae6ca99febaf97f30b7993f55ea66e53))

## [0.52.0](https://github.com/Kong/volcano-cli/compare/v0.51.0...v0.52.0) (2026-10-27)


### Features

* **lavaflow:** manage LavaFlow from the CLI ([#338](https://github.com/Kong/volcano-cli/issues/338)) ([e1fcc70](https://github.com/Kong/volcano-cli/commit/e1fcc705d45d24c0e70fb3236189a79ddeb11153))

## [0.51.0](https://github.com/Kong/volcano-cli/compare/v0.50.0...v0.51.0) (2026-10-26)


### Features

* **feedback:** add volcano feedback command for agent-reported issues ([#319](https://github.com/Kong/volcano-cli/issues/319)) ([cd3d4cb](https://github.com/Kong/volcano-cli/commit/cd3d4cb1213991a0e55754eff72f26aba99646eb))
* **frontends:** deploy another frontend's build with --from ([#321](https://github.com/Kong/volcano-cli/issues/321)) ([9107a67](https://github.com/Kong/volcano-cli/commit/9107a670137c9ab9f7488877e6433f0a14ae8ca1))
* **frontends:** manage frontend routes and accept frontend_routes in config ([#340](https://github.com/Kong/volcano-cli/issues/340)) ([89f6d10](https://github.com/Kong/volcano-cli/commit/89f6d108d4727caa63b68cbc0d47f84810762131))
* **frontends:** manage several custom domains and redirects per frontend ([#323](https://github.com/Kong/volcano-cli/issues/323)) ([4a15e48](https://github.com/Kong/volcano-cli/commit/4a15e487a6f7529b24544216844f3d32801d1069))
* **git:** change a connected repository's root directory ([#341](https://github.com/Kong/volcano-cli/issues/341)) ([8843a83](https://github.com/Kong/volcano-cli/commit/8843a836db05adebdb1d38332fd891cac57c7fa1))
* **notifications:** manage scheduler failure alerts ([#324](https://github.com/Kong/volcano-cli/issues/324)) ([a76344f](https://github.com/Kong/volcano-cli/commit/a76344f376d04c3da4740bc5d460e22819b9df86))

## [0.50.0](https://github.com/Kong/volcano-cli/compare/v0.49.0...v0.50.0) (2026-10-21)


### Features

* **frontends:** attach and switch custom domains with managed TLS ([#332](https://github.com/Kong/volcano-cli/issues/332)) ([0dd0603](https://github.com/Kong/volcano-cli/commit/0dd06032e535a851ee8b047754125445137b0e20))

## [0.49.0](https://github.com/Kong/volcano-cli/compare/v0.48.0...v0.49.0) (2026-10-20)


### Features

* CLI usage telemetry with coding agent detection ([#318](https://github.com/Kong/volcano-cli/issues/318)) ([ec8e731](https://github.com/Kong/volcano-cli/commit/ec8e73186bbd9a9e5ad0234dfa231ad480525033))

## [0.48.0](https://github.com/Kong/volcano-cli/compare/v0.47.0...v0.48.0) (2026-10-20)


### Features

* **connect:** add volcano connect for one-step onboarding ([#317](https://github.com/Kong/volcano-cli/issues/317)) ([9af9590](https://github.com/Kong/volcano-cli/commit/9af9590be6f604225b583242b22c70b0cb4eff8d))

## [0.47.0](https://github.com/Kong/volcano-cli/compare/v0.46.3...v0.47.0) (2026-10-19)


### Features

* **durable:** add durable messages commands ([#302](https://github.com/Kong/volcano-cli/issues/302)) ([4317633](https://github.com/Kong/volcano-cli/commit/43176332196a20681263657feb4637928c97ee3f))

## [0.46.3](https://github.com/Kong/volcano-cli/compare/v0.46.2...v0.46.3) (2026-10-15)


### Bug Fixes

* **api:** let function deploys outlast local dependency installs ([#313](https://github.com/Kong/volcano-cli/issues/313)) ([776336d](https://github.com/Kong/volcano-cli/commit/776336d30f952273190d14aaa135ee9333b27d26))
* **deploy:** wait for durable functions to accept executions ([#316](https://github.com/Kong/volcano-cli/issues/316)) ([caefccb](https://github.com/Kong/volcano-cli/commit/caefccb6f2cf50d30b03016b5535cd98c376751b))

## [0.46.2](https://github.com/Kong/volcano-cli/compare/v0.46.1...v0.46.2) (2026-10-14)


### Bug Fixes

* **sandboxes:** describe billable runtime usage ([#309](https://github.com/Kong/volcano-cli/issues/309)) ([5f21d90](https://github.com/Kong/volcano-cli/commit/5f21d90f6de66d0c5f6580e74b481363d15b3c97))

## [0.46.1](https://github.com/Kong/volcano-cli/compare/v0.46.0...v0.46.1) (2026-10-14)


### Bug Fixes

* **deploy:** accept an env file that names the API the deploy targets ([#307](https://github.com/Kong/volcano-cli/issues/307)) ([1b74a61](https://github.com/Kong/volcano-cli/commit/1b74a61d628411ffb31bbb871132e74de739449f))

## [0.46.0](https://github.com/Kong/volcano-cli/compare/v0.45.0...v0.46.0) (2026-10-14)


### Features

* add volcano deploy to deploy a whole project in one run ([#298](https://github.com/Kong/volcano-cli/issues/298)) ([84ce447](https://github.com/Kong/volcano-cli/commit/84ce4471d659823345190b9bc60940b279b0d713))

## [0.45.0](https://github.com/Kong/volcano-cli/compare/v0.44.2...v0.45.0) (2026-10-14)


### ⚠ BREAKING CHANGES

* "volcano frontends ..." was a hidden, deprecated alias for "volcano cloud frontends ...". It now acts on the local development server. Use "volcano cloud frontends ..." for cloud frontends.

### Features

* deploy and manage frontends in local development ([#297](https://github.com/Kong/volcano-cli/issues/297)) ([b1fb326](https://github.com/Kong/volcano-cli/commit/b1fb32609bb4446452519082123c1048a48d59f7))

## [0.44.2](https://github.com/Kong/volcano-cli/compare/v0.44.1...v0.44.2) (2026-10-13)


### Bug Fixes

* **localmode:** check Postgres health over TCP ([#303](https://github.com/Kong/volcano-cli/issues/303)) ([41b77dc](https://github.com/Kong/volcano-cli/commit/41b77dc7adec1d5839341bb8ebee6a22c592f64a))

## [0.44.1](https://github.com/Kong/volcano-cli/compare/v0.44.0...v0.44.1) (2026-10-13)


### Bug Fixes

* **deps:** bump golang.org/x/text to v0.41.0 and Go to 1.26.9 for security fixes ([#299](https://github.com/Kong/volcano-cli/issues/299)) ([e79486f](https://github.com/Kong/volcano-cli/commit/e79486fd54a5446933d3e0ed154a280fcdbb00a9))

## [0.44.0](https://github.com/Kong/volcano-cli/compare/v0.43.3...v0.44.0) (2026-10-11)


### Features

* **durable:** add durable approvals commands ([#282](https://github.com/Kong/volcano-cli/issues/282)) ([6c7a517](https://github.com/Kong/volcano-cli/commit/6c7a517783a7c4cf692c19082edd7ff47100c3f2))


### Bug Fixes

* **sandboxes:** align CLI with hosting-2 lifetime contract ([#294](https://github.com/Kong/volcano-cli/issues/294)) ([3d5b7f8](https://github.com/Kong/volcano-cli/commit/3d5b7f838b8bf710ff5613e99f7a4884fc67e115))

## [0.43.3](https://github.com/Kong/volcano-cli/compare/v0.43.2...v0.43.3) (2026-10-09)


### Bug Fixes

* remove cloud sandbox CLI E2E test ([#292](https://github.com/Kong/volcano-cli/issues/292)) ([999801d](https://github.com/Kong/volcano-cli/commit/999801d4a2879a13a778443bc071bd7403b1fc0d))

## [0.43.2](https://github.com/Kong/volcano-cli/compare/v0.43.1...v0.43.2) (2026-10-09)


### Bug Fixes

* remove testify from sandbox API E2E tests ([#290](https://github.com/Kong/volcano-cli/issues/290)) ([363b7f2](https://github.com/Kong/volcano-cli/commit/363b7f256640922d722834e0b4f590c1c64d0661))

## [0.43.1](https://github.com/Kong/volcano-cli/compare/v0.43.0...v0.43.1) (2026-10-08)


### Bug Fixes

* **localmode:** reclaim sandbox resources on clean stop ([#288](https://github.com/Kong/volcano-cli/issues/288)) ([7141f90](https://github.com/Kong/volcano-cli/commit/7141f903b1d5ecbfcc95e99ca9c5e36cb6eeb2eb))

## [0.43.0](https://github.com/Kong/volcano-cli/compare/v0.42.0...v0.43.0) (2026-10-08)


### Features

* **sandboxes:** expose custom deployment and source commands ([#281](https://github.com/Kong/volcano-cli/issues/281)) ([8a6af63](https://github.com/Kong/volcano-cli/commit/8a6af635fbb329e239305736cc24408b76a2e3b7))

## [0.42.0](https://github.com/Kong/volcano-cli/compare/v0.41.0...v0.42.0) (2026-10-08)


### Features

* **functions:** set visibility levels and manage frontend function routes ([#256](https://github.com/Kong/volcano-cli/issues/256)) ([c9fe1aa](https://github.com/Kong/volcano-cli/commit/c9fe1aa6fb3e3e9582dca7ae9e0947bbbbdb5fd6))

## [0.41.0](https://github.com/Kong/volcano-cli/compare/v0.40.1...v0.41.0) (2026-10-08)


### Features

* **domains:** verify custom domain ownership from the CLI ([#278](https://github.com/Kong/volcano-cli/issues/278)) ([036e246](https://github.com/Kong/volcano-cli/commit/036e246c0bafb578622d8f3d58d1949a5dca3583))

## [0.40.1](https://github.com/Kong/volcano-cli/compare/v0.40.0...v0.40.1) (2026-10-07)


### Bug Fixes

* **variables:** refuse arguments to deploy; correct frontend and variables docs ([#276](https://github.com/Kong/volcano-cli/issues/276)) ([b6b5532](https://github.com/Kong/volcano-cli/commit/b6b5532510e174fcbcfe31a2c3e724b0a3411ebe))

## [0.40.0](https://github.com/Kong/volcano-cli/compare/v0.39.1...v0.40.0) (2026-10-06)


### Features

* **cli:** publish native Windows arm64 downloads ([#270](https://github.com/Kong/volcano-cli/issues/270)) ([186dce3](https://github.com/Kong/volcano-cli/commit/186dce3f60af607363e89aca7b18537540776073))

## [0.39.1](https://github.com/Kong/volcano-cli/compare/v0.39.0...v0.39.1) (2026-10-06)


### Bug Fixes

* **deps:** move to Go 1.26.8 for security support ([#268](https://github.com/Kong/volcano-cli/issues/268)) ([7489996](https://github.com/Kong/volcano-cli/commit/7489996afa3fbde26a9c155dbc1262b8b8f20d2b))

## [0.39.0](https://github.com/Kong/volcano-cli/compare/v0.38.1...v0.39.0) (2026-10-06)


### Features

* **sandboxes:** expose preview usage command ([#249](https://github.com/Kong/volcano-cli/issues/249)) ([4e30c35](https://github.com/Kong/volcano-cli/commit/4e30c35c98952b85239500028457c1061f702071))

## [0.38.1](https://github.com/Kong/volcano-cli/compare/v0.38.0...v0.38.1) (2026-10-06)


### Bug Fixes

* **setup:** show picker options and test production construction ([#264](https://github.com/Kong/volcano-cli/issues/264)) ([0580524](https://github.com/Kong/volcano-cli/commit/058052471469fd928749a303f5517c39b490e73c))

## [0.38.0](https://github.com/Kong/volcano-cli/compare/v0.37.3...v0.38.0) (2026-10-06)


### Features

* **sandboxes:** add local and cloud CLI commands ([#227](https://github.com/Kong/volcano-cli/issues/227)) ([9689dd5](https://github.com/Kong/volcano-cli/commit/9689dd5fba70d92fac6b61fa829bd7f5d5d36911))


### Bug Fixes

* **ci:** stop the GitHub block from skipping release asset uploads ([#266](https://github.com/Kong/volcano-cli/issues/266)) ([30f4aff](https://github.com/Kong/volcano-cli/commit/30f4affed228f447785f82ae421f5921706aa7e1))

## [0.37.3](https://github.com/Kong/volcano-cli/compare/v0.37.2...v0.37.3) (2026-10-05)


### Bug Fixes

* **cli:** upgrade and install binaries from Volcano downloads ([#259](https://github.com/Kong/volcano-cli/issues/259)) ([4f8eb49](https://github.com/Kong/volcano-cli/commit/4f8eb499e456ee4b5b4bc90a18bf596dc30a0b80))

## [0.37.2](https://github.com/Kong/volcano-cli/compare/v0.37.1...v0.37.2) (2026-10-05)


### Bug Fixes

* **cli:** serve verified releases from Volcano downloads ([#253](https://github.com/Kong/volcano-cli/issues/253)) ([35a9615](https://github.com/Kong/volcano-cli/commit/35a96151cb4d7815955ce54c1474f3ca4bedeaca))

## [0.37.1](https://github.com/Kong/volcano-cli/compare/v0.37.0...v0.37.1) (2026-10-05)


### Bug Fixes

* **deps:** bump kin-openapi, x/mod, and Go 1.25 patch past advisories ([#258](https://github.com/Kong/volcano-cli/issues/258)) ([c72a48a](https://github.com/Kong/volcano-cli/commit/c72a48ab9b69157633a0918d0c4ef251cad6d731))

## [0.37.0](https://github.com/Kong/volcano-cli/compare/v0.36.0...v0.37.0) (2026-10-05)


### Features

* **config:** accept function visibility and frontend function routes ([#255](https://github.com/Kong/volcano-cli/issues/255)) ([c4ec30d](https://github.com/Kong/volcano-cli/commit/c4ec30d4b1c86d935d885f2cb93fc1222b401488))

## [0.36.0](https://github.com/Kong/volcano-cli/compare/v0.35.5...v0.36.0) (2026-09-30)


### Features

* **projects:** support cloud template installations ([#250](https://github.com/Kong/volcano-cli/issues/250)) ([6dcb225](https://github.com/Kong/volcano-cli/commit/6dcb225b89b9b0e868648ab2c2a65da1220704ce))

## [0.35.5](https://github.com/Kong/volcano-cli/compare/v0.35.4...v0.35.5) (2026-09-29)


### Bug Fixes

* **setup:** show guidance when no coding agents are detected ([#247](https://github.com/Kong/volcano-cli/issues/247)) ([b6f785c](https://github.com/Kong/volcano-cli/commit/b6f785c5ddd88db2b000c0b86f08c7bcd9ba7fcf))

## [0.35.4](https://github.com/Kong/volcano-cli/compare/v0.35.3...v0.35.4) (2026-09-28)


### Bug Fixes

* **ci:** pull the AppConfig agent from the GHCR mirror in local-mode checks ([#244](https://github.com/Kong/volcano-cli/issues/244)) ([0a091d9](https://github.com/Kong/volcano-cli/commit/0a091d909161d76239a2bcf0d88afbed52354e97))

## [0.35.3](https://github.com/Kong/volcano-cli/compare/v0.35.2...v0.35.3) (2026-09-28)


### Bug Fixes

* use HOBBY and SUPERAGENT plan names ([#240](https://github.com/Kong/volcano-cli/issues/240)) ([8394586](https://github.com/Kong/volcano-cli/commit/83945861c9df5d44531ead3b6179a621e004343b))

## [0.35.2](https://github.com/Kong/volcano-cli/compare/v0.35.1...v0.35.2) (2026-09-28)


### Bug Fixes

* **frontends:** show safe custom-domain DNS guidance ([#234](https://github.com/Kong/volcano-cli/issues/234)) ([7c67b75](https://github.com/Kong/volcano-cli/commit/7c67b7559461039e66b10744214efbff656e3f33))

## [0.35.1](https://github.com/Kong/volcano-cli/compare/v0.35.0...v0.35.1) (2026-09-27)


### Bug Fixes

* **databases:** describe regions as plain region codes ([#236](https://github.com/Kong/volcano-cli/issues/236)) ([d8211fb](https://github.com/Kong/volcano-cli/commit/d8211fb5fcbc4eb6ca030b979de013733fd81c0f))

## [0.35.0](https://github.com/Kong/volcano-cli/compare/v0.34.3...v0.35.0) (2026-09-27)


### Features

* **installer:** add portable setup option ([#170](https://github.com/Kong/volcano-cli/issues/170)) ([0acf77e](https://github.com/Kong/volcano-cli/commit/0acf77e53e97b28afb58d8aed4624ca37f88d5c3))

## [0.34.3](https://github.com/Kong/volcano-cli/compare/v0.34.2...v0.34.3) (2026-09-27)


### Bug Fixes

* **docs:** link to public configuration reference ([#235](https://github.com/Kong/volcano-cli/issues/235)) ([d364e92](https://github.com/Kong/volcano-cli/commit/d364e92a41a4b3356a43239a1ab13fc9f6cad3eb))

## [0.34.2](https://github.com/Kong/volcano-cli/compare/v0.34.1...v0.34.2) (2026-09-26)


### Bug Fixes

* **ci:** retry AppConfig image pull before local-mode E2E ([#231](https://github.com/Kong/volcano-cli/issues/231)) ([d96bf65](https://github.com/Kong/volcano-cli/commit/d96bf652c92b9753f65c6f6a1ee91a634152a4e7))

## [0.34.1](https://github.com/Kong/volcano-cli/compare/v0.34.0...v0.34.1) (2026-09-25)


### Bug Fixes

* **release:** default CLI binaries to production ([#228](https://github.com/Kong/volcano-cli/issues/228)) ([ef2b80a](https://github.com/Kong/volcano-cli/commit/ef2b80a16c69f0790139b300eba64601eb9600c8))

## [0.34.0](https://github.com/Kong/volcano-cli/compare/v0.33.0...v0.34.0) (2026-09-25)


### Features

* **cli:** add project service-key and usage commands ([#221](https://github.com/Kong/volcano-cli/issues/221)) ([6cd1b9e](https://github.com/Kong/volcano-cli/commit/6cd1b9e2898bf259118d5109cde5f4ca84ae03f1))

## [0.33.0](https://github.com/Kong/volcano-cli/compare/v0.32.1...v0.33.0) (2026-09-24)


### Features

* **durable:** run durable functions in local mode ([#219](https://github.com/Kong/volcano-cli/issues/219)) ([2f646ee](https://github.com/Kong/volcano-cli/commit/2f646ee7760cb9430b3f75f466357c20a2fb5612))

## [0.32.1](https://github.com/Kong/volcano-cli/compare/v0.32.0...v0.32.1) (2026-09-19)


### Bug Fixes

* **test:** expect provider empty durable input ([#216](https://github.com/Kong/volcano-cli/issues/216)) ([38df432](https://github.com/Kong/volcano-cli/commit/38df4327fbb56da1b924e353e2ccc2d28d84bd78))

## [0.32.0](https://github.com/Kong/volcano-cli/compare/v0.31.0...v0.32.0) (2026-09-19)


### Features

* **durable:** add durable logs, and correct the vendored contract ([#198](https://github.com/Kong/volcano-cli/issues/198)) ([a69803b](https://github.com/Kong/volcano-cli/commit/a69803b04d6a15984c4d45eec5803e3958d75063))

## [0.31.0](https://github.com/Kong/volcano-cli/compare/v0.30.0...v0.31.0) (2026-09-18)


### Features

* **access-tokens:** manage project access tokens from the CLI ([#208](https://github.com/Kong/volcano-cli/issues/208)) ([835a61b](https://github.com/Kong/volcano-cli/commit/835a61b73722a6ba2861bc0c782292502fab730a))

## [0.30.0](https://github.com/Kong/volcano-cli/compare/v0.29.0...v0.30.0) (2026-09-18)


### Features

* **config:** support frontend shared variables ([#211](https://github.com/Kong/volcano-cli/issues/211)) ([6918dff](https://github.com/Kong/volcano-cli/commit/6918dff4f044acc0a0118964665a55a2631b2db2))

## [0.29.0](https://github.com/Kong/volcano-cli/compare/v0.28.1...v0.29.0) (2026-09-17)


### Features

* **config:** support frontend variable scopes ([#209](https://github.com/Kong/volcano-cli/issues/209)) ([7c88163](https://github.com/Kong/volcano-cli/commit/7c8816325800b0f2978355fd83696a1147d71f6c))

## [0.28.1](https://github.com/Kong/volcano-cli/compare/v0.28.0...v0.28.1) (2026-09-11)


### Bug Fixes

* **ci:** expect value-free cloud exports ([e03bfdb](https://github.com/Kong/volcano-cli/commit/e03bfdb5fc9584d94059bb42fcfeb0e2b72128ec))

## [0.28.0](https://github.com/Kong/volcano-cli/compare/v0.27.0...v0.28.0) (2026-09-10)


### Features

* **config:** support curated shared variable names ([#189](https://github.com/Kong/volcano-cli/issues/189)) ([8929e7d](https://github.com/Kong/volcano-cli/commit/8929e7d08b5daf899ec4a6889ec684acbb8c3ece))

## [0.27.0](https://github.com/Kong/volcano-cli/compare/v0.26.0...v0.27.0) (2026-09-08)


### Features

* **upgrade:** render credit notices with billing URL (VOL-354) ([#183](https://github.com/Kong/volcano-cli/issues/183)) ([ae0eefe](https://github.com/Kong/volcano-cli/commit/ae0eefe8b665c9fd9ad6b855606aab555df65201))

## [0.26.0](https://github.com/Kong/volcano-cli/compare/v0.25.0...v0.26.0) (2026-09-08)


### Features

* **durable:** volcano cloud durable command group ([#188](https://github.com/Kong/volcano-cli/issues/188)) ([9abf247](https://github.com/Kong/volcano-cli/commit/9abf2474a31dcf1a82a4a48b3886ec9f10235b12))

## [0.25.0](https://github.com/Kong/volcano-cli/compare/v0.24.2...v0.25.0) (2026-09-08)


### Features

* **projects:** add project rename command ([#187](https://github.com/Kong/volcano-cli/issues/187)) ([5dd242f](https://github.com/Kong/volcano-cli/commit/5dd242f1ef3ac6c0d6a0c254291531e1705cc6c9))

## [0.24.2](https://github.com/Kong/volcano-cli/compare/v0.24.1...v0.24.2) (2026-09-08)


### Bug Fixes

* **tests:** fail the function rollout wait on a failed invocation ([#192](https://github.com/Kong/volcano-cli/issues/192)) ([9972c9a](https://github.com/Kong/volcano-cli/commit/9972c9ab946cf41145cab20671a14dd95c4ce989))

## [0.24.1](https://github.com/Kong/volcano-cli/compare/v0.24.0...v0.24.1) (2026-09-08)


### Bug Fixes

* **tests:** wait for the invoked function to converge on the newest deploy ([#190](https://github.com/Kong/volcano-cli/issues/190)) ([86c0fd7](https://github.com/Kong/volcano-cli/commit/86c0fd7465e442b7d47446e4f60ad34fe48157e9))

## [0.24.0](https://github.com/Kong/volcano-cli/compare/v0.23.2...v0.24.0) (2026-09-06)


### Features

* **functions:** send function variable scope on deploy ([#184](https://github.com/Kong/volcano-cli/issues/184)) ([38f1d04](https://github.com/Kong/volcano-cli/commit/38f1d04cb53746a9661e8639e826e2d453dfe2f1))

## [0.23.2](https://github.com/Kong/volcano-cli/compare/v0.23.1...v0.23.2) (2026-09-01)


### Bug Fixes

* **release:** include freshly created PRs ([#182](https://github.com/Kong/volcano-cli/issues/182)) ([2b246de](https://github.com/Kong/volcano-cli/commit/2b246de6a06fdcea94ae44133e80cf0541302524))
* **release:** read checks with workflow token ([#180](https://github.com/Kong/volcano-cli/issues/180)) ([9c2b0a8](https://github.com/Kong/volcano-cli/commit/9c2b0a8d8fd84d38c396ec9f620535bdb166d258))

## [0.23.1](https://github.com/Kong/volcano-cli/compare/v0.23.0...v0.23.1) (2026-09-01)


### Bug Fixes

* **config:** accept function invocation metadata ([#177](https://github.com/Kong/volcano-cli/issues/177)) ([81ebaf7](https://github.com/Kong/volcano-cli/commit/81ebaf76a938a9321649099fb786472a5ac9dfb3))
* **release:** bypass reviews after checks ([#179](https://github.com/Kong/volcano-cli/issues/179)) ([8f58add](https://github.com/Kong/volcano-cli/commit/8f58addb4f4bfe91d2a7c8e2954195e9c64dceaa))

## [0.23.0](https://github.com/Kong/volcano-cli/compare/v0.22.1...v0.23.0) (2026-08-26)


### Features

* **databases:** manage database backups and restores from the CLI ([#168](https://github.com/Kong/volcano-cli/issues/168)) ([b4209aa](https://github.com/Kong/volcano-cli/commit/b4209aab8cd3ca1902e8c2b9c2d3a718c920e095))


### Bug Fixes

* **databases:** show branch names the API accepts and say when a string is withheld ([#169](https://github.com/Kong/volcano-cli/issues/169)) ([205f3e2](https://github.com/Kong/volcano-cli/commit/205f3e24221719cd97496a2ebaef6ee7948f0ffd))
* **localmode:** regenerate the compose template from volcano-hosting ([#172](https://github.com/Kong/volcano-cli/issues/172)) ([7b68d7e](https://github.com/Kong/volcano-cli/commit/7b68d7e8527384b97aa705fa34fca0d7ba6ea029))

## [0.22.1](https://github.com/Kong/volcano-cli/compare/v0.22.0...v0.22.1) (2026-08-20)


### Bug Fixes

* **git:** follow git's push routing, and correct a wrong justification from [#159](https://github.com/Kong/volcano-cli/issues/159) ([#165](https://github.com/Kong/volcano-cli/issues/165)) ([a8e6bf1](https://github.com/Kong/volcano-cli/commit/a8e6bf1e0b961313dd569c2de2de7695efa189a3))

## [0.22.0](https://github.com/Kong/volcano-cli/compare/v0.21.2...v0.22.0) (2026-08-20)


### Features

* **git:** connect and disconnect a project's GitHub repository ([#159](https://github.com/Kong/volcano-cli/issues/159)) ([e455992](https://github.com/Kong/volcano-cli/commit/e4559925ce526bec2dccfadd3e6b415138cdef20))

## [0.21.2](https://github.com/Kong/volcano-cli/compare/v0.21.1...v0.21.2) (2026-08-20)


### Bug Fixes

* **databases:** accept the 202 a branch reset now returns ([#162](https://github.com/Kong/volcano-cli/issues/162)) ([1a8bceb](https://github.com/Kong/volcano-cli/commit/1a8bceb05f7483cae0dfe34e0efc3a45ca92bb0b))

## [0.21.1](https://github.com/Kong/volcano-cli/compare/v0.21.0...v0.21.1) (2026-08-19)


### Bug Fixes

* **databases:** use an underscore branch name in the cloud E2E test ([#160](https://github.com/Kong/volcano-cli/issues/160)) ([823feb1](https://github.com/Kong/volcano-cli/commit/823feb193b1e618356155b7228c98dccefb4f386))

## [0.21.0](https://github.com/Kong/volcano-cli/compare/v0.20.0...v0.21.0) (2026-08-18)


### Features

* **databases:** manage database branches from the CLI ([#157](https://github.com/Kong/volcano-cli/issues/157)) ([5a6e7c8](https://github.com/Kong/volcano-cli/commit/5a6e7c858ce018ceb047e88c58d50b6edb01b2ca))

## [0.20.0](https://github.com/Kong/volcano-cli/compare/v0.19.4...v0.20.0) (2026-08-09)


### Features

* email domain lock ([#153](https://github.com/Kong/volcano-cli/issues/153)) ([f1ae924](https://github.com/Kong/volcano-cli/commit/f1ae92473a6c83fad44891a70dca33994a07b2fc))

## [0.19.4](https://github.com/Kong/volcano-cli/compare/v0.19.3...v0.19.4) (2026-08-03)


### Bug Fixes

* **localmode:** sync compose template with volcano-hosting ([#151](https://github.com/Kong/volcano-cli/issues/151)) ([b2626fd](https://github.com/Kong/volcano-cli/commit/b2626fddbd3e5ba0af379d794029c0be94e3e685))

## [0.19.3](https://github.com/Kong/volcano-cli/compare/v0.19.2...v0.19.3) (2026-07-30)


### Bug Fixes

* **logs:** match server LogEvent body field, docs fixes (VOL-648 sub-tickets) ([#149](https://github.com/Kong/volcano-cli/issues/149)) ([057dbac](https://github.com/Kong/volcano-cli/commit/057dbacc011611245a1c956b1eb47a18ee2b6a40))

## [0.19.2](https://github.com/Kong/volcano-cli/compare/v0.19.1...v0.19.2) (2026-07-30)


### Bug Fixes

* **ci:** retry gh release API calls in publish-cli on transient 5xx ([#145](https://github.com/Kong/volcano-cli/issues/145)) ([8ee30c5](https://github.com/Kong/volcano-cli/commit/8ee30c5bfb2dc90138461a78992079009d19b026))

## [0.19.1](https://github.com/Kong/volcano-cli/compare/v0.19.0...v0.19.1) (2026-07-30)


### Bug Fixes

* **setup:** allow --yes alongside --agent and --manual ([#146](https://github.com/Kong/volcano-cli/issues/146)) ([133d2d7](https://github.com/Kong/volcano-cli/commit/133d2d7ff459d0cab5172824071d97600f117b73))

## [0.19.0](https://github.com/Kong/volcano-cli/compare/v0.18.0...v0.19.0) (2026-07-30)


### ⚠ BREAKING CHANGES

* **ci:** remove nightly release channel ([#142](https://github.com/Kong/volcano-cli/issues/142))

### Miscellaneous Chores

* **ci:** remove nightly release channel ([#142](https://github.com/Kong/volcano-cli/issues/142)) ([e0bb106](https://github.com/Kong/volcano-cli/commit/e0bb10619f8d1a01311f1e3c64f6b07770974c70))

## [0.18.0](https://github.com/Kong/volcano-cli/compare/v0.17.0...v0.18.0) (2026-07-29)


### Features

* **docs:** source docs from volcano-docs and weight CLI section higher ([#134](https://github.com/Kong/volcano-cli/issues/134)) ([936aabd](https://github.com/Kong/volcano-cli/commit/936aabd87d35f665e7e7d3abdddfb3ecc940cded))

## [0.17.0](https://github.com/Kong/volcano-cli/compare/v0.16.0...v0.17.0) (2026-07-29)


### ⚠ BREAKING CHANGES

* **setup:** rename --harness flag to --agent ([#139](https://github.com/Kong/volcano-cli/issues/139))

### Features

* **setup:** rename --harness flag to --agent ([#139](https://github.com/Kong/volcano-cli/issues/139)) ([8a29003](https://github.com/Kong/volcano-cli/commit/8a2900314e9d6d7f5756ed8f16098313fec77cf0))

## [0.16.0](https://github.com/Kong/volcano-cli/compare/v0.15.2...v0.16.0) (2026-07-29)


### Features

* **ci:** auto-bump Homebrew tap on stable release ([#135](https://github.com/Kong/volcano-cli/issues/135)) ([492a8e4](https://github.com/Kong/volcano-cli/commit/492a8e4b07be97841a7ce3c0d9db11d46990ad53))

## [0.15.2](https://github.com/Kong/volcano-cli/compare/v0.15.1...v0.15.2) (2026-07-28)


### Bug Fixes

* **api:** clearer error when the Volcano API is unreachable ([#130](https://github.com/Kong/volcano-cli/issues/130)) ([91a6282](https://github.com/Kong/volcano-cli/commit/91a6282f830b9fd994df643475cd1f3d98d6be8d))

## [0.15.1](https://github.com/Kong/volcano-cli/compare/v0.15.0...v0.15.1) (2026-07-28)


### Bug Fixes

* **setup:** color CTA heading volcano-400 ([#129](https://github.com/Kong/volcano-cli/issues/129)) ([46eb79a](https://github.com/Kong/volcano-cli/commit/46eb79abe3d7a893a9ca1217bca94e4ef959be88))

## [0.15.0](https://github.com/Kong/volcano-cli/compare/v0.14.1...v0.15.0) (2026-07-27)


### Features

* **setup:** give space/enter/esc key hints distinct colors ([#126](https://github.com/Kong/volcano-cli/issues/126)) ([7110614](https://github.com/Kong/volcano-cli/commit/71106143ccac71a6fda68c8d0eed446193d5acdc))

## [0.14.1](https://github.com/Kong/volcano-cli/compare/v0.14.0...v0.14.1) (2026-07-27)


### Bug Fixes

* better deployments ([#79](https://github.com/Kong/volcano-cli/issues/79)) ([e665f4b](https://github.com/Kong/volcano-cli/commit/e665f4b5cd79ca06036952042eb2d66cba2dbf0d))

## [0.14.0](https://github.com/Kong/volcano-cli/compare/v0.13.1...v0.14.0) (2026-07-27)


### Features

* **setup:** render setup CTA example prompt in volcano-600 ([#121](https://github.com/Kong/volcano-cli/issues/121)) ([6b2eeee](https://github.com/Kong/volcano-cli/commit/6b2eeee21e8c93b619b2f85b4a66e002c937ba03))

## [0.13.1](https://github.com/Kong/volcano-cli/compare/v0.13.0...v0.13.1) (2026-07-27)


### Bug Fixes

* **ci:** nightly publish hits GitHub 1000-asset-per-release cap ([#120](https://github.com/Kong/volcano-cli/issues/120)) ([fc4aa62](https://github.com/Kong/volcano-cli/commit/fc4aa6273197c76c9a93782422f3b7aa26f42184))

## [0.13.0](https://github.com/Kong/volcano-cli/compare/v0.12.1...v0.13.0) (2026-07-27)


### Features

* **cli:** apply setup color theme across all command output ([#115](https://github.com/Kong/volcano-cli/issues/115)) ([f909d16](https://github.com/Kong/volcano-cli/commit/f909d16ed7d043dce2060c07cf1cfcad08d9d46a))

## [0.12.1](https://github.com/Kong/volcano-cli/compare/v0.12.0...v0.12.1) (2026-07-27)


### Bug Fixes

* **localmode:** correct prod image default and first-party env forwarding for volcano start ([#116](https://github.com/Kong/volcano-cli/issues/116)) ([8eaf3c5](https://github.com/Kong/volcano-cli/commit/8eaf3c564c28eeb53317c7df032848420aee55fe))

## [0.12.0](https://github.com/Kong/volcano-cli/compare/v0.11.0...v0.12.0) (2026-07-27)


### Features

* **setup:** update marketplace plugins on rerun instead of no-op ([#113](https://github.com/Kong/volcano-cli/issues/113)) ([b6ce3d3](https://github.com/Kong/volcano-cli/commit/b6ce3d30e7f2aad8613b662d2ba18eef2bcd3b6b))

## [0.11.0](https://github.com/Kong/volcano-cli/compare/v0.10.0...v0.11.0) (2026-07-26)


### Features

* **setup:** replace install spinner with looping volcano eruption animation ([#111](https://github.com/Kong/volcano-cli/issues/111)) ([24d45f9](https://github.com/Kong/volcano-cli/commit/24d45f93b488b703df5362b719b9f4336b6fae8a))

## [0.10.0](https://github.com/Kong/volcano-cli/compare/v0.9.0...v0.10.0) (2026-07-26)


### Features

* **setup:** full-word status marks in the report ([#108](https://github.com/Kong/volcano-cli/issues/108)) ([5fc0077](https://github.com/Kong/volcano-cli/commit/5fc0077a82500061d449541755986868b08caa9b))

## [0.9.0](https://github.com/Kong/volcano-cli/compare/v0.8.0...v0.9.0) (2026-07-26)


### Features

* **setup:** interactive, agent-safe harness selection ([#107](https://github.com/Kong/volcano-cli/issues/107)) ([458767c](https://github.com/Kong/volcano-cli/commit/458767c039c858045fd8e3a708c665565a5a7850))

## [0.8.0](https://github.com/Kong/volcano-cli/compare/v0.7.2...v0.8.0) (2026-07-26)


### Features

* **doctor:** add volcano doctor local-dev prerequisite checks ([#105](https://github.com/Kong/volcano-cli/issues/105)) ([fbd15a4](https://github.com/Kong/volcano-cli/commit/fbd15a4aad180e7f7b352b2eb82c2212572b2719))

## [0.7.2](https://github.com/Kong/volcano-cli/compare/v0.7.1...v0.7.2) (2026-07-26)


### Bug Fixes

* **setup:** keep the real reason on detected-but-failed harnesses ([#102](https://github.com/Kong/volcano-cli/issues/102)) ([0e3944d](https://github.com/Kong/volcano-cli/commit/0e3944de9619a78cd24235f14bcae2b9f10643c6))

## [0.7.1](https://github.com/Kong/volcano-cli/compare/v0.7.0...v0.7.1) (2026-07-26)


### Bug Fixes

* **upgrade:** skip package-manager reinstall when already on the latest release ([#99](https://github.com/Kong/volcano-cli/issues/99)) ([33ede5f](https://github.com/Kong/volcano-cli/commit/33ede5f98b1d7b259c76830f509257621674645e))

## [0.7.0](https://github.com/Kong/volcano-cli/compare/v0.6.3...v0.7.0) (2026-07-26)


### Features

* **setup:** print a build CTA after a successful install ([#98](https://github.com/Kong/volcano-cli/issues/98)) ([264f2f6](https://github.com/Kong/volcano-cli/commit/264f2f69a99fcc1d5f80ba0b20c128751423b383))

## [0.6.3](https://github.com/Kong/volcano-cli/compare/v0.6.2...v0.6.3) (2026-07-25)


### Bug Fixes

* **setup:** tolerate already-registered plugins on marketplace rerun ([#96](https://github.com/Kong/volcano-cli/issues/96)) ([7866a9e](https://github.com/Kong/volcano-cli/commit/7866a9e730085d3257311f2ba4026a4a45fd6804))

## [0.6.2](https://github.com/Kong/volcano-cli/compare/v0.6.1...v0.6.2) (2026-07-25)


### Bug Fixes

* **setup:** show only harnesses that install, drop the rest ([#94](https://github.com/Kong/volcano-cli/issues/94)) ([00da55f](https://github.com/Kong/volcano-cli/commit/00da55fb54d79eec4092413d5f8d2685f241fb49))

## [0.6.1](https://github.com/Kong/volcano-cli/compare/v0.6.0...v0.6.1) (2026-07-25)


### Bug Fixes

* **ci:** default all CLI release builds to staging so latest/npm install staging during the testing phase ([#92](https://github.com/Kong/volcano-cli/issues/92)) ([a2c3140](https://github.com/Kong/volcano-cli/commit/a2c3140c7bc2c8dbbf94c5e168d4eafed05a3f27))

## [0.6.0](https://github.com/Kong/volcano-cli/compare/v0.5.0...v0.6.0) (2026-07-25)


### Features

* **setup:** add volcano setup to install agent skills/plugins into detected harnesses ([#88](https://github.com/Kong/volcano-cli/issues/88)) ([7a46b68](https://github.com/Kong/volcano-cli/commit/7a46b6880bad967e9aee09d31bddc253d554a162))


### Bug Fixes

* default CLI release builds to staging for testing phase ([#68](https://github.com/Kong/volcano-cli/issues/68)) ([99daffe](https://github.com/Kong/volcano-cli/commit/99daffee2b109d0449b88ecd00a74151ccd0cb72))

## [0.5.0](https://github.com/Kong/volcano-cli/compare/v0.4.0...v0.5.0) (2026-07-23)


### Features

* **cli:** add 'volcano projects keys' command to retrieve a project's anon key ([#86](https://github.com/Kong/volcano-cli/issues/86)) ([4b05290](https://github.com/Kong/volcano-cli/commit/4b0529070a8abc870c86e1296498d36efb938258))

## [0.4.0](https://github.com/Kong/volcano-cli/compare/v0.3.0...v0.4.0) (2026-07-23)


### Features

* **cli:** add --debug / VOLCANO_DEBUG to trace API requests and responses ([#84](https://github.com/Kong/volcano-cli/issues/84)) ([03d043e](https://github.com/Kong/volcano-cli/commit/03d043ed8f3acfefb272b87c7d98b16335f663ba))

## [0.3.0](https://github.com/Kong/volcano-cli/compare/v0.2.2...v0.3.0) (2026-07-23)


### Features

* **upgrade:** upgrade via the package manager the CLI was installed with ([#81](https://github.com/Kong/volcano-cli/issues/81)) ([1e37498](https://github.com/Kong/volcano-cli/commit/1e37498aba5e2309b116565b9065c4f417f40bf7))


### Bug Fixes

* **local:** pull the latest default local-mode image on volcano start ([#82](https://github.com/Kong/volcano-cli/issues/82)) ([c44df04](https://github.com/Kong/volcano-cli/commit/c44df04155bfe583692b9769c2121970173eceb3))

## [0.2.2](https://github.com/Kong/volcano-cli/compare/v0.2.1...v0.2.2) (2026-07-23)


### Bug Fixes

* **local:** send no credential in local mode so all commands work the same way ([#78](https://github.com/Kong/volcano-cli/issues/78)) ([eb97e07](https://github.com/Kong/volcano-cli/commit/eb97e07b8c3ee4af7d48a299a0a03e7257141a90))

## [0.2.1](https://github.com/Kong/volcano-cli/compare/v0.2.0...v0.2.1) (2026-07-22)


### Bug Fixes

* **auth:** stop routing login through a Volcano Web page that doesn't exist for it ([#75](https://github.com/Kong/volcano-cli/issues/75)) ([294d66c](https://github.com/Kong/volcano-cli/commit/294d66c4a4d27a846d3b4bd7fb1a88275b7aa2d9))

## [0.2.0](https://github.com/Kong/volcano-cli/compare/v0.1.3...v0.2.0) (2026-07-22)


### Features

* **config:** derive VOLCANO_WEB_URL from VOLCANO_API_URL by convention ([#74](https://github.com/Kong/volcano-cli/issues/74)) ([3f2d7bf](https://github.com/Kong/volcano-cli/commit/3f2d7bfd3081effdfaef6661558d14395ca1f897))

## [0.1.3](https://github.com/Kong/volcano-cli/compare/v0.1.2...v0.1.3) (2026-07-22)


### Bug Fixes

* **auth:** route browser login through Volcano Web's login page ([#72](https://github.com/Kong/volcano-cli/issues/72)) ([cb74671](https://github.com/Kong/volcano-cli/commit/cb746711fd827f8d33edeb9b840ca5c9452c08de))

## [0.1.2](https://github.com/Kong/volcano-cli/compare/v0.1.1...v0.1.2) (2026-07-22)


### Bug Fixes

* **api:** suppress non-JSON error bodies that look like markup or are too large ([#69](https://github.com/Kong/volcano-cli/issues/69)) ([41d7cce](https://github.com/Kong/volcano-cli/commit/41d7cce0a9c93301be458d2f4310109e7377dca8))

## [0.1.1](https://github.com/Kong/volcano-cli/compare/v0.1.0...v0.1.1) (2026-07-15)


### Continuous Integration

* add Release Please stable release flow with GitHub App token [VOL-367] ([#38](https://github.com/Kong/volcano-cli/issues/38)) ([4729595](https://github.com/Kong/volcano-cli/commit/4729595bf3002fbe7218fd23985d2613d1b31576))
