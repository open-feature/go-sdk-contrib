# Changelog

## [3.0.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v2.3.0...tests/flagd/v3.0.0) (2026-12-30)


### ⚠ BREAKING CHANGES

* bucket on any context type; (fractional re-assignment) ([#932](https://github.com/open-feature/go-sdk-contrib/issues/932))

### ✨ New Features

* bucket on any context type; (fractional re-assignment) ([#932](https://github.com/open-feature/go-sdk-contrib/issues/932)) ([4eda95c](https://github.com/open-feature/go-sdk-contrib/commit/4eda95caf7372f21c468cf121e19057ce5123317))
* **flagd:** add new context enrichment approach for in-process provider ([#730](https://github.com/open-feature/go-sdk-contrib/issues/730)) ([fa4217b](https://github.com/open-feature/go-sdk-contrib/commit/fa4217b185b745eb9f4b59f76e0aab1b46616c9a))
* **flagd:** support the resolve operator ([#1181](https://github.com/open-feature/go-sdk-contrib/issues/1181)) ([f82fdbf](https://github.com/open-feature/go-sdk-contrib/commit/f82fdbfc89b0139ca1606f5fd6ac0646fea3a9db))
* **tests/flagd:** add strict mode; fix event and metadata steps ([#1192](https://github.com/open-feature/go-sdk-contrib/issues/1192)) ([1e1e07d](https://github.com/open-feature/go-sdk-contrib/commit/1e1e07db6a3bc8793cd90d17fe446da0dda9f191))

## [2.3.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v2.2.0...tests/flagd/v2.3.0) (2026-09-23)


### 🐛 Bug Fixes

* **tests/flagd:** check the envoy service lookup before using it ([#960](https://github.com/open-feature/go-sdk-contrib/issues/960)) ([5048378](https://github.com/open-feature/go-sdk-contrib/commit/5048378964d02e234e8a15fae951e1120a537760))


### ✨ New Features

* **flagd:** add missing options, use gRPC on wire ([#949](https://github.com/open-feature/go-sdk-contrib/issues/949)) ([0ff787c](https://github.com/open-feature/go-sdk-contrib/commit/0ff787c97726670604e92160aa0b913a86981b92))

## [2.2.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v2.1.0...tests/flagd/v2.2.0) (2026-09-11)


### ⚠ BREAKING CHANGES

* remove "null" -> nil conversion ([#958](https://github.com/open-feature/go-sdk-contrib/issues/958))

### 🐛 Bug Fixes

* remove "null" -&gt; nil conversion ([#958](https://github.com/open-feature/go-sdk-contrib/issues/958)) ([97bfc96](https://github.com/open-feature/go-sdk-contrib/commit/97bfc9657e02dbe8548fe79f64d681ebe6bcf7f2))
* **security:** update module github.com/moby/buildkit to v0.31.1 [security] ([#945](https://github.com/open-feature/go-sdk-contrib/issues/945)) ([8d275ab](https://github.com/open-feature/go-sdk-contrib/commit/8d275abcb77d512168a1a6b328d7a45ab2aef806))

## [2.1.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v2.0.2...tests/flagd/v2.1.0) (2026-07-22)


### ⚠ BREAKING CHANGES

* DISABLED is a successful evaluation (still defaults) ([#896](https://github.com/open-feature/go-sdk-contrib/issues/896))

### 🐛 Bug Fixes

* core lib update for various custom operator conformance fixes ([#874](https://github.com/open-feature/go-sdk-contrib/issues/874)) ([df6230b](https://github.com/open-feature/go-sdk-contrib/commit/df6230b72b4a99a03929189cdab4c61641fc9e78))


### ✨ New Features

* DISABLED is a successful evaluation (still defaults) ([#896](https://github.com/open-feature/go-sdk-contrib/issues/896)) ([f1d251a](https://github.com/open-feature/go-sdk-contrib/commit/f1d251ae6618cbb35e9033639781cc9ac99aaa73))

## [2.0.2](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v2.0.1...tests/flagd/v2.0.2) (2026-03-19)


### 🐛 Bug Fixes

* suppress noisy test log output ([559ab31](https://github.com/open-feature/go-sdk-contrib/commit/559ab31d8c7092674a17a28dc8b7b5552ac71b6a))

## [2.0.1](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v2.0.0...tests/flagd/v2.0.1) (2026-03-19)


### 🐛 Bug Fixes

* update test module for v2 ([4673c19](https://github.com/open-feature/go-sdk-contrib/commit/4673c19f2d331a9ec38a0a6fcd392ddde768a9fd))

## [2.0.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.7.0...tests/flagd/v2.0.0) (2026-03-11)


### ⚠ BREAKING CHANGES

* add graceful defaulting to code defaults ([#841](https://github.com/open-feature/go-sdk-contrib/issues/841))

### 🐛 Bug Fixes

* implement deadline to fix indefinite init ([#823](https://github.com/open-feature/go-sdk-contrib/issues/823)) ([24c1bba](https://github.com/open-feature/go-sdk-contrib/commit/24c1bbad9476b4be632e5dae263b40abc9a1b80d))


### ✨ New Features

* add graceful defaulting to code defaults ([#841](https://github.com/open-feature/go-sdk-contrib/issues/841)) ([b4269b7](https://github.com/open-feature/go-sdk-contrib/commit/b4269b7cfabab90ec6223df34561ff1473208166))

## [1.7.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.6.0...tests/flagd/v1.7.0) (2026-01-16)


### 🐛 Bug Fixes

* **flagd:** configurable retry backoff after each sync cycle error ([#756](https://github.com/open-feature/go-sdk-contrib/issues/756)) ([#806](https://github.com/open-feature/go-sdk-contrib/issues/806)) ([0791fa1](https://github.com/open-feature/go-sdk-contrib/commit/0791fa182c376bfc7c5109403e5f99799a64c87e))
* **flagd:** do not retry for certain status codes ([#756](https://github.com/open-feature/go-sdk-contrib/issues/756)) ([#799](https://github.com/open-feature/go-sdk-contrib/issues/799)) ([e01a99e](https://github.com/open-feature/go-sdk-contrib/commit/e01a99ed8a0b54a2c09ed9c2aa4f5cd658769e78))


### ✨ New Features

* **go-feature-flag-inprocess:** update go-feature-flag dep to v1.49.0 ([#821](https://github.com/open-feature/go-sdk-contrib/issues/821)) ([6fa5a89](https://github.com/open-feature/go-sdk-contrib/commit/6fa5a8914f838db8507eea4d19d6a07521184afc))

## [1.6.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.5.1...tests/flagd/v1.6.0) (2025-11-27)


### 🐛 Bug Fixes

* **security:** update module github.com/docker/compose/v2 to v2.40.2 [security] ([#785](https://github.com/open-feature/go-sdk-contrib/issues/785)) ([805823f](https://github.com/open-feature/go-sdk-contrib/commit/805823f5ded2d81359fd7663804beb50f30d52f7))


### ✨ New Features

* **flagd:** add eventing with graceperiod for inprocess resolver ([#744](https://github.com/open-feature/go-sdk-contrib/issues/744)) ([a9fabb6](https://github.com/open-feature/go-sdk-contrib/commit/a9fabb623d22b6a1ef888722ffe68686031309b8))

## [1.5.1](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.5.0...tests/flagd/v1.5.1) (2025-10-30)


### 🐛 Bug Fixes

* add missing configuration for tests ([#738](https://github.com/open-feature/go-sdk-contrib/issues/738)) ([8f21b1f](https://github.com/open-feature/go-sdk-contrib/commit/8f21b1fc1452649149a493caeb100f01bdca7cd9))
* remove custom tag (leftover) ([#740](https://github.com/open-feature/go-sdk-contrib/issues/740)) ([49ba246](https://github.com/open-feature/go-sdk-contrib/commit/49ba246cac6a13ff76a7cda4a6346982064c380e))

## [1.5.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.4.2...tests/flagd/v1.5.0) (2025-09-05)


### ✨ New Features

* comprehensive flagd e2e testing framework with testcontainers integration ([#732](https://github.com/open-feature/go-sdk-contrib/issues/732)) ([e3ec17b](https://github.com/open-feature/go-sdk-contrib/commit/e3ec17bdc7140582582a5df1154b6044cbf5b640))

## [1.4.2](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.4.1...tests/flagd/v1.4.2) (2025-09-02)


### 🐛 Bug Fixes

* **deps:** bump open-feature/go-sdk from v1.11 to v1.15 ([#686](https://github.com/open-feature/go-sdk-contrib/issues/686)) ([ce87102](https://github.com/open-feature/go-sdk-contrib/commit/ce871021d0c45d3c992bb00b33c8b7a8e337e9a3))

## [1.4.1](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.4.0...tests/flagd/v1.4.1) (2024-03-18)


### 🧹 Chore

* bump Go to version 1.21 ([#452](https://github.com/open-feature/go-sdk-contrib/issues/452)) ([7ec90ce](https://github.com/open-feature/go-sdk-contrib/commit/7ec90ce4f9b06670187561afd9e342eed4228be1))
* update flagd e2e tests ([#466](https://github.com/open-feature/go-sdk-contrib/issues/466)) ([a8ee306](https://github.com/open-feature/go-sdk-contrib/commit/a8ee3068bd3b174bc75a6aeefa0441c61a5b43f7))

## [1.4.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.3.3...tests/flagd/v1.4.0) (2024-01-31)


### ✨ New Features

* domain specific provider for e2e tests ([#443](https://github.com/open-feature/go-sdk-contrib/issues/443)) ([b77d0f5](https://github.com/open-feature/go-sdk-contrib/commit/b77d0f533cbb93a4f4056c392cd8f4a6b47501c0))

## [1.3.3](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.3.2...tests/flagd/v1.3.3) (2024-01-23)


### 🧹 Chore

* improve e2e test registration ([#400](https://github.com/open-feature/go-sdk-contrib/issues/400)) ([b22105c](https://github.com/open-feature/go-sdk-contrib/commit/b22105c392e24ce592020a5f1f652547bb5a89e0))
* update to go-sdk 1.9.0 ([#404](https://github.com/open-feature/go-sdk-contrib/issues/404)) ([11fa3ab](https://github.com/open-feature/go-sdk-contrib/commit/11fa3aba065a6dd81caca30e76efc16fb64a25e3))

## [1.3.2](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.3.1...tests/flagd/v1.3.2) (2023-11-14)


### 🐛 Bug Fixes

* fix flagd dependencies ([#380](https://github.com/open-feature/go-sdk-contrib/issues/380)) ([b7baa69](https://github.com/open-feature/go-sdk-contrib/commit/b7baa6990e05f46637917d83b07dbe0f741d0036))

## [1.3.1](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.3.0...tests/flagd/v1.3.1) (2023-09-18)


### 🐛 Bug Fixes

* error handing, add e2e tests ([#334](https://github.com/open-feature/go-sdk-contrib/issues/334)) ([dfc3b5a](https://github.com/open-feature/go-sdk-contrib/commit/dfc3b5a73e6708aa852a2f2651468de96a754694))

## [1.3.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.2.4...tests/flagd/v1.3.0) (2023-09-11)


### ✨ New Features

* Eventing support for flagd provider ([#317](https://github.com/open-feature/go-sdk-contrib/issues/317)) ([6b373cb](https://github.com/open-feature/go-sdk-contrib/commit/6b373cb393729c6f1f2a31b334cf06fac65dd369))
* flagd json eval suite ([#328](https://github.com/open-feature/go-sdk-contrib/issues/328)) ([d36f0c5](https://github.com/open-feature/go-sdk-contrib/commit/d36f0c50a003a7583bcfdd078219cd46fe7bd77d))

## [1.2.4](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.2.3...tests/flagd/v1.2.4) (2023-07-21)


### 🐛 Bug Fixes

* lint correction on tests ([#276](https://github.com/open-feature/go-sdk-contrib/issues/276)) ([b972274](https://github.com/open-feature/go-sdk-contrib/commit/b972274655638dd09c90b5974a9f8aca0b04ca13))

## [1.2.3](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.2.2...tests/flagd/v1.2.3) (2023-07-18)


### 🧹 Chore

* update module github.com/open-feature/go-sdk to v1.4.0 ([#223](https://github.com/open-feature/go-sdk-contrib/issues/223)) ([7c8ea46](https://github.com/open-feature/go-sdk-contrib/commit/7c8ea46e3e094f746dbf6d80ba6a1b606314e8d7))

## [1.2.2](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.2.1...tests/flagd/v1.2.2) (2023-05-11)


### 🧹 Chore

* fix flagd dependencies after mono repo split ([#172](https://github.com/open-feature/go-sdk-contrib/issues/172)) ([4b10a18](https://github.com/open-feature/go-sdk-contrib/commit/4b10a1833bad5b7f91c6fe2a4c4c2395e14657e4))

## [1.2.1](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.2.0...tests/flagd/v1.2.1) (2023-02-27)


### Bug Fixes

* only reset state if necessary ([#126](https://github.com/open-feature/go-sdk-contrib/issues/126)) ([51b1a83](https://github.com/open-feature/go-sdk-contrib/commit/51b1a83a93311c4b377574176f3f3ed04a7eabb1))

## [1.2.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.1.0...tests/flagd/v1.2.0) (2023-02-24)


### Features

* use symbolic links to bypass flagd receiving empty state in file changes ([#123](https://github.com/open-feature/go-sdk-contrib/issues/123)) ([9ad24f1](https://github.com/open-feature/go-sdk-contrib/commit/9ad24f10028173ebcbdde161a5aa9c8c8f71a9ed))

## [1.1.0](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.0.1...tests/flagd/v1.1.0) (2023-02-13)


### Features

* allow ProviderOptions to be given to scenario initializations ([#113](https://github.com/open-feature/go-sdk-contrib/issues/113)) ([3c6c249](https://github.com/open-feature/go-sdk-contrib/commit/3c6c249f412c2fb1a841b36007bfd9f57a082eb4))

## [1.0.1](https://github.com/open-feature/go-sdk-contrib/compare/tests/flagd/v1.0.0...tests/flagd/v1.0.1) (2023-01-26)


### Bug Fixes

* tidy workspaces ([#97](https://github.com/open-feature/go-sdk-contrib/issues/97)) ([c71a5ec](https://github.com/open-feature/go-sdk-contrib/commit/c71a5ec7686ec0572bb47f17dbca7e0ec48252d7))

## 1.0.0 (2023-01-25)


### Features

* flagd integration tests module ([#96](https://github.com/open-feature/go-sdk-contrib/issues/96)) ([cf69fa4](https://github.com/open-feature/go-sdk-contrib/commit/cf69fa4c2214caae34bb9592388b6918e09e451f))
