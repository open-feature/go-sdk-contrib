# Changelog

## [1.4.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.3.0...providers/go-feature-flag/v1.4.0) (2026-12-26)


### ✨ New Features

* **go-feature-flag:** Bump in-process evaluation module to v0.8.5 ([#1176](https://github.com/open-feature/go-sdk-contrib/issues/1176)) ([40f3ff6](https://github.com/open-feature/go-sdk-contrib/commit/40f3ff6ec7fe614e9e62b0782551e5f0cf3c8410))

## [1.3.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.2.0...providers/go-feature-flag/v1.3.0) (2026-12-13)


### 🐛 Bug Fixes

* **go-feature-flag:** emit ProviderReady when in-process recovers from stale with a changed config ([#1111](https://github.com/open-feature/go-sdk-contrib/issues/1111)) ([cc90d85](https://github.com/open-feature/go-sdk-contrib/commit/cc90d85cc689cf50fdd76dd08acfe952973bf3c2))


### ✨ New Features

* **go-feature-flag:** Bump in-process evaluation module to v0.8.4 ([#1167](https://github.com/open-feature/go-sdk-contrib/issues/1167)) ([588bec6](https://github.com/open-feature/go-sdk-contrib/commit/588bec66755b964099cb87015017ed0eb9870c02))

## [1.2.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.1.3...providers/go-feature-flag/v1.2.0) (2026-11-17)


### ✨ New Features

* **go-feature-flag:** Bump in-process evaluation module to v0.8.0 ([#1074](https://github.com/open-feature/go-sdk-contrib/issues/1074)) ([5478aeb](https://github.com/open-feature/go-sdk-contrib/commit/5478aeb67a6e94f5dc6556bc07400ca3f9d7b1cd))
* **go-feature-flag:** Bump in-process evaluation module to v0.8.1 ([#1096](https://github.com/open-feature/go-sdk-contrib/issues/1096)) ([567f88d](https://github.com/open-feature/go-sdk-contrib/commit/567f88d2e8e585e79ba1a6e36bfb239c3582c00e))

## [1.1.3](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.1.2...providers/go-feature-flag/v1.1.3) (2026-10-12)


### 🐛 Bug Fixes

* **go-feature-flag:** respect trackEvents in the in-process data collector ([#1034](https://github.com/open-feature/go-sdk-contrib/issues/1034)) ([092134b](https://github.com/open-feature/go-sdk-contrib/commit/092134b6421453040469c964e76483156d1102da))

## [1.1.2](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.1.1...providers/go-feature-flag/v1.1.2) (2026-10-07)


### 🐛 Bug Fixes

* **go-feature-flag:** do not block flag evaluation on data collector sends ([#1024](https://github.com/open-feature/go-sdk-contrib/issues/1024)) ([a28cb76](https://github.com/open-feature/go-sdk-contrib/commit/a28cb76717dcb7e6aa1bf5dbe2532d58a939ca0b))

## [1.1.1](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.1.0...providers/go-feature-flag/v1.1.1) (2026-07-02)


### 🐛 Bug Fixes

* **go-feature-flag:** Typo in the readme file ([#911](https://github.com/open-feature/go-sdk-contrib/issues/911)) ([03ad519](https://github.com/open-feature/go-sdk-contrib/commit/03ad519b6e8bfc906ad18cb2046b345710a9af4c))

## [1.1.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.0.1...providers/go-feature-flag/v1.1.0) (2026-05-11)


### ✨ New Features

* **go-feature-flag:** add caching support for remote evaluation ([#868](https://github.com/open-feature/go-sdk-contrib/issues/868)) ([14e6034](https://github.com/open-feature/go-sdk-contrib/commit/14e6034c699c023d500821ce0475d6128caaa421))

## [1.0.1](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v1.0.0...providers/go-feature-flag/v1.0.1) (2026-03-30)


### 🐛 Bug Fixes

* **go-feature-flag:** Bump OFREP to fix the issue with `withHeader`. ([#862](https://github.com/open-feature/go-sdk-contrib/issues/862)) ([e9404be](https://github.com/open-feature/go-sdk-contrib/commit/e9404be014f3f6ae7fadc678cbd17c156d9328d0))

## [1.0.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.7...providers/go-feature-flag/v1.0.0) (2026-03-30)


### ⚠ BREAKING CHANGES

* **go-feature-flag:** add in-process flag evaluation support + tracking ([#851](https://github.com/open-feature/go-sdk-contrib/issues/851))

### ✨ New Features

* **go-feature-flag:** add in-process flag evaluation support + tracking ([#851](https://github.com/open-feature/go-sdk-contrib/issues/851)) ([0b44677](https://github.com/open-feature/go-sdk-contrib/commit/0b44677ab580af9bf740da494ebb037e6beb7ecf))

## [0.2.7](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.6...providers/go-feature-flag/v0.2.7) (2025-11-28)


### 🐛 Bug Fixes

* **deps:** update module github.com/stretchr/testify to v1.10.0 ([#718](https://github.com/open-feature/go-sdk-contrib/issues/718)) ([d7963ff](https://github.com/open-feature/go-sdk-contrib/commit/d7963ff4f0a9bd25968efca31b92fdfd886a9e92))
* **go-feature-flag:** Remove unused variables ([#747](https://github.com/open-feature/go-sdk-contrib/issues/747)) ([0d3648c](https://github.com/open-feature/go-sdk-contrib/commit/0d3648c93504d0a57aef94d146c7211890dadd28))

## [0.2.6](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.5...providers/go-feature-flag/v0.2.6) (2025-06-20)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.15.1 ([#681](https://github.com/open-feature/go-sdk-contrib/issues/681)) ([8fd544f](https://github.com/open-feature/go-sdk-contrib/commit/8fd544ff81fd25eed655a214aa1ae1906a436f0d))
* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/ofrep to v0.1.6 ([#708](https://github.com/open-feature/go-sdk-contrib/issues/708)) ([77e2c32](https://github.com/open-feature/go-sdk-contrib/commit/77e2c32d694459fd2e5dcfd2f9ad0b427365ac23))


### 🧹 Chore

* **deps:** update dependency go to v1.24.3 ([#661](https://github.com/open-feature/go-sdk-contrib/issues/661)) ([bc218c1](https://github.com/open-feature/go-sdk-contrib/commit/bc218c12116e77af17f19fc773ee458df0d4d4b0))
* **deps:** update dependency go to v1.24.4 ([#689](https://github.com/open-feature/go-sdk-contrib/issues/689)) ([23da33c](https://github.com/open-feature/go-sdk-contrib/commit/23da33c7a89c269960652a588185c94d6e6d254c))

## [0.2.5](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.4...providers/go-feature-flag/v0.2.5) (2025-03-27)


### 🧹 Chore

* **deps:** update dependency go to v1.24.1 ([#564](https://github.com/open-feature/go-sdk-contrib/issues/564)) ([2a99abc](https://github.com/open-feature/go-sdk-contrib/commit/2a99abc0a4afbb54e8acc2149daaeecbecc3b694))

## [0.2.4](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.3...providers/go-feature-flag/v0.2.4) (2025-03-05)


### 🧹 Chore

* **go-feature-flag:** Support new hook format ([#641](https://github.com/open-feature/go-sdk-contrib/issues/641)) ([192d45a](https://github.com/open-feature/go-sdk-contrib/commit/192d45ae37a0e10b6831a87ca02729d84171b911))

## [0.2.3](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.2...providers/go-feature-flag/v0.2.3) (2025-02-10)


### ✨ New Features

* **gofeatureflag:** Support exporterMetadata in evaluation API ([#621](https://github.com/open-feature/go-sdk-contrib/issues/621)) ([ec4421e](https://github.com/open-feature/go-sdk-contrib/commit/ec4421ed6f54f9c06953664411863e24ea75b7fa))

## [0.2.2](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.1...providers/go-feature-flag/v0.2.2) (2025-01-23)


### ✨ New Features

* Support Exporter Metadata ([#614](https://github.com/open-feature/go-sdk-contrib/issues/614)) ([f2b732f](https://github.com/open-feature/go-sdk-contrib/commit/f2b732fb06eaa76c3ba65f8129ad450b5003e4c7))


### 📚 Documentation

* **GOFF:** update examples in the readme ([#612](https://github.com/open-feature/go-sdk-contrib/issues/612)) ([f6bd743](https://github.com/open-feature/go-sdk-contrib/commit/f6bd743cdbc183e750e451da3d8d919cdaac78fb))

## [0.2.1](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.2.0...providers/go-feature-flag/v0.2.1) (2024-09-10)


### 🐛 Bug Fixes

* Calling `err.Error()` on nil error causes panic ([#579](https://github.com/open-feature/go-sdk-contrib/issues/579)) ([4c85501](https://github.com/open-feature/go-sdk-contrib/commit/4c855019d912982cd30f2c940e0908892c68410b))


### 🧹 Chore

* add license to module ([#554](https://github.com/open-feature/go-sdk-contrib/issues/554)) ([abb7657](https://github.com/open-feature/go-sdk-contrib/commit/abb76571c373582f36837587400104eb754c01b9))

## [0.2.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.38...providers/go-feature-flag/v0.2.0) (2024-08-14)


### ⚠ BREAKING CHANGES

* **go-feature-flag:** GO Feature Flag provider rebuild  ([#547](https://github.com/open-feature/go-sdk-contrib/issues/547))

### ✨ New Features

* **go-feature-flag:** GO Feature Flag provider rebuild  ([#547](https://github.com/open-feature/go-sdk-contrib/issues/547)) ([6d77738](https://github.com/open-feature/go-sdk-contrib/commit/6d777384214f981d6e247ad6b0a13b26aaec591a))

## [0.1.38](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.37...providers/go-feature-flag/v0.1.38) (2024-07-30)


### ✨ New Features

* **fo-feature-flag:** add DisableCacheMetrics to disable metrics collector ([#542](https://github.com/open-feature/go-sdk-contrib/issues/542)) ([163aacf](https://github.com/open-feature/go-sdk-contrib/commit/163aacffc14c79f640e6191546c0781e9314022e))

## [0.1.37](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.36...providers/go-feature-flag/v0.1.37) (2024-05-25)


### 🧹 Chore

* **deps:** update dependency go to v1.22.3 ([#500](https://github.com/open-feature/go-sdk-contrib/issues/500)) ([54e6bd8](https://github.com/open-feature/go-sdk-contrib/commit/54e6bd897b38d4491037f832345f30cf38e03bd5))

## [0.1.36](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.35...providers/go-feature-flag/v0.1.36) (2024-04-24)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.11.0 ([#501](https://github.com/open-feature/go-sdk-contrib/issues/501)) ([3f0eaa5](https://github.com/open-feature/go-sdk-contrib/commit/3f0eaa575500baa663dc24dbfc6cf8214565471f))

## [0.1.35](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.34...providers/go-feature-flag/v0.1.35) (2024-04-12)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.25.0 ([#502](https://github.com/open-feature/go-sdk-contrib/issues/502)) ([9e6366c](https://github.com/open-feature/go-sdk-contrib/commit/9e6366c3e76618b2f4cbd16cc2ac8a2e9596c1ba))

## [0.1.34](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.33...providers/go-feature-flag/v0.1.34) (2024-04-05)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.10.0 ([#469](https://github.com/open-feature/go-sdk-contrib/issues/469)) ([21810af](https://github.com/open-feature/go-sdk-contrib/commit/21810afc33fce9a3940ec9dc59e65f140fcbaa57))
* **deps:** update module github.com/stretchr/testify to v1.9.0 ([#470](https://github.com/open-feature/go-sdk-contrib/issues/470)) ([5263567](https://github.com/open-feature/go-sdk-contrib/commit/52635679b633e01e23196885a4a98d3cecbc8822))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.24.0 ([#472](https://github.com/open-feature/go-sdk-contrib/issues/472)) ([dfd254e](https://github.com/open-feature/go-sdk-contrib/commit/dfd254eeeadd7333d24a87b90407766613bebd68))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.24.2 ([#485](https://github.com/open-feature/go-sdk-contrib/issues/485)) ([eb092d4](https://github.com/open-feature/go-sdk-contrib/commit/eb092d4637b8ee2160b36928ea0e50425dad2752))

## [0.1.33](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.32...providers/go-feature-flag/v0.1.33) (2024-01-23)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.21.0 ([#424](https://github.com/open-feature/go-sdk-contrib/issues/424)) ([37d1958](https://github.com/open-feature/go-sdk-contrib/commit/37d19581843b09d1905efcf612bf2c3707a574f4))

## [0.1.32](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.31...providers/go-feature-flag/v0.1.32) (2023-12-12)


### 🧹 Chore

* update to go-sdk 1.9.0 ([#404](https://github.com/open-feature/go-sdk-contrib/issues/404)) ([11fa3ab](https://github.com/open-feature/go-sdk-contrib/commit/11fa3aba065a6dd81caca30e76efc16fb64a25e3))

## [0.1.31](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.30...providers/go-feature-flag/v0.1.31) (2023-11-17)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.18.1 ([#367](https://github.com/open-feature/go-sdk-contrib/issues/367)) ([74d5be6](https://github.com/open-feature/go-sdk-contrib/commit/74d5be67d42c87fd86e4ed83a3ab6698cb61db15))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.18.2 ([#386](https://github.com/open-feature/go-sdk-contrib/issues/386)) ([b819ad9](https://github.com/open-feature/go-sdk-contrib/commit/b819ad9229122182d5012920464692f7d793c1a5))

## [0.1.30](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.29...providers/go-feature-flag/v0.1.30) (2023-10-19)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.8.0 ([#329](https://github.com/open-feature/go-sdk-contrib/issues/329)) ([c99b527](https://github.com/open-feature/go-sdk-contrib/commit/c99b52728bad9dce52bfb78a08ae5f4eea83a397))

## [0.1.29](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.28...providers/go-feature-flag/v0.1.29) (2023-10-04)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.15.2 ([#343](https://github.com/open-feature/go-sdk-contrib/issues/343)) ([847330f](https://github.com/open-feature/go-sdk-contrib/commit/847330f3b871c4f4f669dcceb586d4db7b3b25b1))

## [0.1.28](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.27...providers/go-feature-flag/v0.1.28) (2023-09-05)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.7.0 ([#315](https://github.com/open-feature/go-sdk-contrib/issues/315)) ([3f049ad](https://github.com/open-feature/go-sdk-contrib/commit/3f049ad34e93c3b9b9d4cf5a2e56f3777eb858e6))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.15.1 ([#319](https://github.com/open-feature/go-sdk-contrib/issues/319)) ([818fae8](https://github.com/open-feature/go-sdk-contrib/commit/818fae824430d91d25a33f111ee086f3b34aea1a))

## [0.1.27](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.26...providers/go-feature-flag/v0.1.27) (2023-08-21)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.14.1 ([#309](https://github.com/open-feature/go-sdk-contrib/issues/309)) ([1ae0ffa](https://github.com/open-feature/go-sdk-contrib/commit/1ae0ffa31cce316742474bd089c11237f414f2eb))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.15.0 ([#316](https://github.com/open-feature/go-sdk-contrib/issues/316)) ([58713dd](https://github.com/open-feature/go-sdk-contrib/commit/58713dd2ae9ccecc4959c108850250aeebce8f31))

## [0.1.26](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.25...providers/go-feature-flag/v0.1.26) (2023-08-03)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.14.0 ([#305](https://github.com/open-feature/go-sdk-contrib/issues/305)) ([551e8c0](https://github.com/open-feature/go-sdk-contrib/commit/551e8c03b757a584c106a6e999b09b09ce4ba33e))

## [0.1.25](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.24...providers/go-feature-flag/v0.1.25) (2023-08-02)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.6.0 ([#289](https://github.com/open-feature/go-sdk-contrib/issues/289)) ([13eeb48](https://github.com/open-feature/go-sdk-contrib/commit/13eeb482ee3d69c5fb8100563501c2250b6454f1))

## [0.1.24](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.23...providers/go-feature-flag/v0.1.24) (2023-08-02)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.13.0 ([#290](https://github.com/open-feature/go-sdk-contrib/issues/290)) ([71efa79](https://github.com/open-feature/go-sdk-contrib/commit/71efa79ed71a4f0db605f352e21b8818abd146f2))
* go-feature-flag sdk - cache key ([#282](https://github.com/open-feature/go-sdk-contrib/issues/282)) ([4b28f1c](https://github.com/open-feature/go-sdk-contrib/commit/4b28f1cfd6bd50896161bba5b16162ec61821907))

## [0.1.23](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.22...providers/go-feature-flag/v0.1.23) (2023-07-21)


### 🐛 Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.5.1 ([#263](https://github.com/open-feature/go-sdk-contrib/issues/263)) ([c75ffd6](https://github.com/open-feature/go-sdk-contrib/commit/c75ffd6017689a86860dec92c1a1564b6145f0c9))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.12.1 ([#269](https://github.com/open-feature/go-sdk-contrib/issues/269)) ([c33e306](https://github.com/open-feature/go-sdk-contrib/commit/c33e30613d20179e96e1b0b63229ea5419fbd1dd))
* lint correction on tests ([#276](https://github.com/open-feature/go-sdk-contrib/issues/276)) ([b972274](https://github.com/open-feature/go-sdk-contrib/commit/b972274655638dd09c90b5974a9f8aca0b04ca13))

## [0.1.22](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.21...providers/go-feature-flag/v0.1.22) (2023-07-03)


### 🧹 Chore

* Stop using userBuilder to use evaluationContext instead  ([#255](https://github.com/open-feature/go-sdk-contrib/issues/255)) ([3000469](https://github.com/open-feature/go-sdk-contrib/commit/300046988384aacb67d77cae2f8fa3d26ff47cac))

## [0.1.21](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.20...providers/go-feature-flag/v0.1.21) (2023-06-27)


### ✨ New Features

* Return CACHED reason when using cache ([#250](https://github.com/open-feature/go-sdk-contrib/issues/250)) ([1043924](https://github.com/open-feature/go-sdk-contrib/commit/1043924810e38ac1beaac18b1aef32efdfe60e2a))


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.12.0 ([#252](https://github.com/open-feature/go-sdk-contrib/issues/252)) ([ae90007](https://github.com/open-feature/go-sdk-contrib/commit/ae90007b6ea7e6b820fcc49c47cafe8945984412))

## [0.1.20](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.19...providers/go-feature-flag/v0.1.20) (2023-06-09)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.11.0 ([#238](https://github.com/open-feature/go-sdk-contrib/issues/238)) ([116ab72](https://github.com/open-feature/go-sdk-contrib/commit/116ab723dac546ab08392271a16f804b41672cef))

## [0.1.19](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.18...providers/go-feature-flag/v0.1.19) (2023-05-31)


### 🐛 Bug Fixes

* **deps:** update module github.com/stretchr/testify to v1.8.4 ([#229](https://github.com/open-feature/go-sdk-contrib/issues/229)) ([d75b066](https://github.com/open-feature/go-sdk-contrib/commit/d75b0666417a0b0e46cbe4f157e34765fe9bc7d9))

## [0.1.18](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.17...providers/go-feature-flag/v0.1.18) (2023-05-29)


### 🧹 Chore

* update module github.com/open-feature/go-sdk to v1.4.0 ([#223](https://github.com/open-feature/go-sdk-contrib/issues/223)) ([7c8ea46](https://github.com/open-feature/go-sdk-contrib/commit/7c8ea46e3e094f746dbf6d80ba6a1b606314e8d7))

## [0.1.17](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.16...providers/go-feature-flag/v0.1.17) (2023-05-25)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.10.4 ([#220](https://github.com/open-feature/go-sdk-contrib/issues/220)) ([dddc5f4](https://github.com/open-feature/go-sdk-contrib/commit/dddc5f4c66fbc775988ce8a7f6d20090adcbc0f3))

## [0.1.16](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.15...providers/go-feature-flag/v0.1.16) (2023-05-19)


### 🐛 Bug Fixes

* **deps:** update module github.com/stretchr/testify to v1.8.3 ([#213](https://github.com/open-feature/go-sdk-contrib/issues/213)) ([4282bbe](https://github.com/open-feature/go-sdk-contrib/commit/4282bbe2bcccda3c4f59f6fe7cfd272df90e675e))

## [0.1.15](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.14...providers/go-feature-flag/v0.1.15) (2023-05-15)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.10.3 ([#210](https://github.com/open-feature/go-sdk-contrib/issues/210)) ([e59cf55](https://github.com/open-feature/go-sdk-contrib/commit/e59cf55e48565f2a31b311bbbf9e73ca24ae3b70))

## [0.1.14](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.13...providers/go-feature-flag/v0.1.14) (2023-05-10)


### ✨ New Features

* (GO Feature Flag provider) introducing cache in the provider ([#181](https://github.com/open-feature/go-sdk-contrib/issues/181)) ([62f0821](https://github.com/open-feature/go-sdk-contrib/commit/62f0821d4ba16ec42041de497cd2538e8e7ea9bc))

## [0.1.13](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.12...providers/go-feature-flag/v0.1.13) (2023-05-09)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.10.2 ([#196](https://github.com/open-feature/go-sdk-contrib/issues/196)) ([f23f371](https://github.com/open-feature/go-sdk-contrib/commit/f23f371eaf5073b0022667d3563abad4ac102d0a))

## [0.1.12](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.11...providers/go-feature-flag/v0.1.12) (2023-05-03)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.10.1 ([#190](https://github.com/open-feature/go-sdk-contrib/issues/190)) ([8f4de16](https://github.com/open-feature/go-sdk-contrib/commit/8f4de162173ad12e5404aaa91cbab68504341828))

## [0.1.11](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.10...providers/go-feature-flag/v0.1.11) (2023-04-28)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.10.0 ([#187](https://github.com/open-feature/go-sdk-contrib/issues/187)) ([8f940f3](https://github.com/open-feature/go-sdk-contrib/commit/8f940f38da15d456b9d5d872bb2da9437556193d))

## [0.1.10](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.9...providers/go-feature-flag/v0.1.10) (2023-04-26)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.9.1 ([#182](https://github.com/open-feature/go-sdk-contrib/issues/182)) ([a3df498](https://github.com/open-feature/go-sdk-contrib/commit/a3df498c2ad9d83c460ce4b554520e690a120ce4))

## [0.1.9](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.8...providers/go-feature-flag/v0.1.9) (2023-04-19)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.8.0 ([#171](https://github.com/open-feature/go-sdk-contrib/issues/171)) ([34afb69](https://github.com/open-feature/go-sdk-contrib/commit/34afb6919b4e7d8ffb3925c197d49b951852894d))

## [0.1.8](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.7...providers/go-feature-flag/v0.1.8) (2023-04-07)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.7.0 ([#164](https://github.com/open-feature/go-sdk-contrib/issues/164)) ([cfe726d](https://github.com/open-feature/go-sdk-contrib/commit/cfe726d7702b3bb099c6f0b61ff77c9d4de1756b))

## [0.1.7](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.6...providers/go-feature-flag/v0.1.7) (2023-04-07)


### ✨ New Features

* Support apiKey for GO Feature Flag relay proxy v1.7.0 ([#166](https://github.com/open-feature/go-sdk-contrib/issues/166)) ([9836b5f](https://github.com/open-feature/go-sdk-contrib/commit/9836b5f2648e367a6619f655d88059b17f3a8745))

## [0.1.6](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.5...providers/go-feature-flag/v0.1.6) (2023-03-24)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.6.0 ([#154](https://github.com/open-feature/go-sdk-contrib/issues/154)) ([d9293a5](https://github.com/open-feature/go-sdk-contrib/commit/d9293a5668e1bb371ed1cde8b125f43523cf7952))
* rename default variation to keep consistency ([#155](https://github.com/open-feature/go-sdk-contrib/issues/155)) ([ac5dbaa](https://github.com/open-feature/go-sdk-contrib/commit/ac5dbaa755c029f1509520ee398b9e5126ad451a))

## [0.1.5](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.4...providers/go-feature-flag/v0.1.5) (2023-03-21)


### 🐛 Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.4.0 ([#124](https://github.com/open-feature/go-sdk-contrib/issues/124)) ([9fc4dca](https://github.com/open-feature/go-sdk-contrib/commit/9fc4dca72a2880fd2fb28f6b656cb2abfef6c7ef))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.5.1 ([#152](https://github.com/open-feature/go-sdk-contrib/issues/152)) ([99b96a7](https://github.com/open-feature/go-sdk-contrib/commit/99b96a741954d1556b11af41ce3e76dc5dbc255d))

## [0.1.4](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.3...providers/go-feature-flag/v0.1.4) (2023-02-21)


### Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.2.0 ([#103](https://github.com/open-feature/go-sdk-contrib/issues/103)) ([eedb577](https://github.com/open-feature/go-sdk-contrib/commit/eedb577745fd98d5189132ebbaa8eb82bdf99dd8))
* **deps:** update module github.com/thomaspoignant/go-feature-flag to v1.2.2 ([#105](https://github.com/open-feature/go-sdk-contrib/issues/105)) ([aee48a7](https://github.com/open-feature/go-sdk-contrib/commit/aee48a74de6a0624e2f3836022c222ce994af50b))

## [0.1.3](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.2...providers/go-feature-flag/v0.1.3) (2023-02-03)


### Features

* Update provider to be compatible with GO Feature Flag v1.0.0 ([#102](https://github.com/open-feature/go-sdk-contrib/issues/102)) ([77bf37d](https://github.com/open-feature/go-sdk-contrib/commit/77bf37d50c3e41f7290c632db5ef352710949e49))

## [0.1.2](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag/v0.1.1...providers/go-feature-flag/v0.1.2) (2023-01-31)


### Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk to v1.1.0 ([#91](https://github.com/open-feature/go-sdk-contrib/issues/91)) ([35f39f8](https://github.com/open-feature/go-sdk-contrib/commit/35f39f8f002006cc35c3620f3c33d6f96ebfab42))

## [0.1.1](https://github.com/open-feature/go-sdk-contrib/compare/providers/go-feature-flag-v0.1.0...providers/go-feature-flag/v0.1.1) (2023-01-07)


### Bug Fixes

* **deps:** update module github.com/thomaspoignant/go-feature-flag to v0.28.2 ([#71](https://github.com/open-feature/go-sdk-contrib/issues/71)) ([9435118](https://github.com/open-feature/go-sdk-contrib/commit/94351180732f0d4135229b02d3b8d1d046d09c47))
