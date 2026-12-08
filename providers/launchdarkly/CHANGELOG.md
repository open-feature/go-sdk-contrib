# Changelog

## [0.2.1](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.2.0...providers/launchdarkly/v0.2.1) (2026-12-08)


### ✨ New Features

* **go-feature-flag:** Bump in-process evaluation module to v0.8.2 ([#1097](https://github.com/open-feature/go-sdk-contrib/issues/1097)) ([8f93f65](https://github.com/open-feature/go-sdk-contrib/commit/8f93f653145824d2ac8d7a1c1776eaa1e4334975))

## [0.2.0](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.7...providers/launchdarkly/v0.2.0) (2026-10-26)


### ⚠ BREAKING CHANGES

* **launchdarkly:** Pass the caller's context to LaunchDarkly evaluations ([#1022](https://github.com/open-feature/go-sdk-contrib/issues/1022))

### ✨ New Features

* **launchdarkly:** Pass the caller's context to LaunchDarkly evaluations ([#1022](https://github.com/open-feature/go-sdk-contrib/issues/1022)) ([c52efa3](https://github.com/open-feature/go-sdk-contrib/commit/c52efa3e2d56630b872ff37ca9244656f1ed05ba))

## [0.1.7](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.6...providers/launchdarkly/v0.1.7) (2026-09-10)


### 🐛 Bug Fixes

* **launchdarkly:** pass slog-style attributes to Logger ([#950](https://github.com/open-feature/go-sdk-contrib/issues/950)) ([b427818](https://github.com/open-feature/go-sdk-contrib/commit/b42781876abdee42255955a882f60f4c4e49c905))
* **launchdarkly:** skip the reserved targetingKey attribute in multi-contexts ([#951](https://github.com/open-feature/go-sdk-contrib/issues/951)) ([546286d](https://github.com/open-feature/go-sdk-contrib/commit/546286d5abf6aa9e635e0cbc37a8cd39f7b23171))

## [0.1.6](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.5...providers/launchdarkly/v0.1.6) (2025-11-25)


### 🐛 Bug Fixes

* **deps:** bump open-feature/go-sdk from v1.11 to v1.15 ([#686](https://github.com/open-feature/go-sdk-contrib/issues/686)) ([ce87102](https://github.com/open-feature/go-sdk-contrib/commit/ce871021d0c45d3c992bb00b33c8b7a8e337e9a3))
* **deps:** update golang.org/x/exp digest to 7e4ce0a ([#515](https://github.com/open-feature/go-sdk-contrib/issues/515)) ([4a04445](https://github.com/open-feature/go-sdk-contrib/commit/4a04445ee4e327bc0cfe497f0d7bab64697b8b61))
* **deps:** update golang.org/x/exp digest to b7579e2 ([#679](https://github.com/open-feature/go-sdk-contrib/issues/679)) ([a6372f9](https://github.com/open-feature/go-sdk-contrib/commit/a6372f91b262d2f81b90bfa9e76d722ad480378b))
* **deps:** update module github.com/launchdarkly/go-server-sdk/v7 to v7.11.0 ([#709](https://github.com/open-feature/go-sdk-contrib/issues/709)) ([ee56e7d](https://github.com/open-feature/go-sdk-contrib/commit/ee56e7d52eaef4901cc39083dd244fd476707899))
* **deps:** update module github.com/open-feature/go-sdk to v1.15.1 ([#681](https://github.com/open-feature/go-sdk-contrib/issues/681)) ([8fd544f](https://github.com/open-feature/go-sdk-contrib/commit/8fd544ff81fd25eed655a214aa1ae1906a436f0d))


### ✨ New Features

* **launchdarkly:** Implement openfeature.StateHandler interface for clean shutdowns ([#758](https://github.com/open-feature/go-sdk-contrib/issues/758)) ([4a38849](https://github.com/open-feature/go-sdk-contrib/commit/4a3884988ed292f4d564dc6754ea97bd4efcd274))

## [0.1.5](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.4...providers/launchdarkly/v0.1.5) (2024-09-10)


### 🐛 Bug Fixes

* **deps:** update golang.org/x/exp digest to 1b97071 ([#379](https://github.com/open-feature/go-sdk-contrib/issues/379)) ([d2b2f1e](https://github.com/open-feature/go-sdk-contrib/commit/d2b2f1e19d5d6e9168174dc2d0196453a57ecac1))
* **deps:** update golang.org/x/exp digest to 814bf88 ([#453](https://github.com/open-feature/go-sdk-contrib/issues/453)) ([80cdaaa](https://github.com/open-feature/go-sdk-contrib/commit/80cdaaa9fa5ffa25eee3dd0de98588ad66aa5f2e))
* **deps:** update golang.org/x/exp digest to a685a6e ([#479](https://github.com/open-feature/go-sdk-contrib/issues/479)) ([e55c610](https://github.com/open-feature/go-sdk-contrib/commit/e55c610e419589d9bfc3a90089391cbe615d71c7))
* **deps:** update golang.org/x/exp digest to fe59bbe ([#497](https://github.com/open-feature/go-sdk-contrib/issues/497)) ([19dafe9](https://github.com/open-feature/go-sdk-contrib/commit/19dafe937a0c367a4c2b419b45be27d17d90bce2))
* **deps:** update module github.com/launchdarkly/go-server-sdk/v6 to v6.2.0 ([#492](https://github.com/open-feature/go-sdk-contrib/issues/492)) ([eb97cb7](https://github.com/open-feature/go-sdk-contrib/commit/eb97cb7a31145156d403ae7cf99843908f429040))
* **deps:** update module github.com/launchdarkly/go-server-sdk/v6 to v7 ([#370](https://github.com/open-feature/go-sdk-contrib/issues/370)) ([402ba16](https://github.com/open-feature/go-sdk-contrib/commit/402ba1610fd0d1a734d166da17544495a2c7628f))
* **deps:** update module github.com/launchdarkly/go-server-sdk/v7 to v7.6.2 ([#565](https://github.com/open-feature/go-sdk-contrib/issues/565)) ([6d92716](https://github.com/open-feature/go-sdk-contrib/commit/6d927163c15143419e88c96f7931ebb5ad7b03c7))
* **deps:** update module github.com/open-feature/go-sdk to v1.10.0 ([#469](https://github.com/open-feature/go-sdk-contrib/issues/469)) ([21810af](https://github.com/open-feature/go-sdk-contrib/commit/21810afc33fce9a3940ec9dc59e65f140fcbaa57))
* **deps:** update module github.com/open-feature/go-sdk to v1.11.0 ([#501](https://github.com/open-feature/go-sdk-contrib/issues/501)) ([3f0eaa5](https://github.com/open-feature/go-sdk-contrib/commit/3f0eaa575500baa663dc24dbfc6cf8214565471f))
* use narrow local LDClient interface, not *LDClient struct ([#532](https://github.com/open-feature/go-sdk-contrib/issues/532)) ([7c65a54](https://github.com/open-feature/go-sdk-contrib/commit/7c65a549a301a2be69380f4f0f14d9b6cdf35dda))


### ✨ New Features

* **deps:** Upgrade LaunchDarkly SDK version to v7 ([#525](https://github.com/open-feature/go-sdk-contrib/issues/525)) ([95ab5d1](https://github.com/open-feature/go-sdk-contrib/commit/95ab5d139aab4722873cf54df4d6c1e0948034bd))


### 🧹 Chore

* add license to module ([#554](https://github.com/open-feature/go-sdk-contrib/issues/554)) ([abb7657](https://github.com/open-feature/go-sdk-contrib/commit/abb76571c373582f36837587400104eb754c01b9))
* bump Go to version 1.21 ([#452](https://github.com/open-feature/go-sdk-contrib/issues/452)) ([7ec90ce](https://github.com/open-feature/go-sdk-contrib/commit/7ec90ce4f9b06670187561afd9e342eed4228be1))


### 📚 Documentation

* add details of OpenFeature to LaunchDarkly context mapping ([#531](https://github.com/open-feature/go-sdk-contrib/issues/531)) ([51508ef](https://github.com/open-feature/go-sdk-contrib/commit/51508ef682388ca50981ae02cf844c642dd57842))
* change code in launchdarkly readme from JSON to javascript ([#533](https://github.com/open-feature/go-sdk-contrib/issues/533)) ([e4be360](https://github.com/open-feature/go-sdk-contrib/commit/e4be3605983c4fc10dd8c944b2f790743015af15))

## [0.1.4](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.3...providers/launchdarkly/v0.1.4) (2024-01-19)


### 🐛 Bug Fixes

* **deps:** update golang.org/x/exp digest to 7918f67 ([#308](https://github.com/open-feature/go-sdk-contrib/issues/308)) ([658ac6d](https://github.com/open-feature/go-sdk-contrib/commit/658ac6dee60ae9b455ead73e63b70b1cfed0444f))
* **deps:** update module github.com/launchdarkly/go-sdk-common/v3 to v3.1.0 ([#355](https://github.com/open-feature/go-sdk-contrib/issues/355)) ([c1de190](https://github.com/open-feature/go-sdk-contrib/commit/c1de190948cb33d9e5fd04a3ffad2e770844d16a))
* **deps:** update module github.com/launchdarkly/go-server-sdk/v6 to v6.1.1 ([#349](https://github.com/open-feature/go-sdk-contrib/issues/349)) ([d14883e](https://github.com/open-feature/go-sdk-contrib/commit/d14883eb37c18a46852cd713e2538151f5d797ec))
* **deps:** update module github.com/open-feature/go-sdk to v1.7.0 ([#315](https://github.com/open-feature/go-sdk-contrib/issues/315)) ([3f049ad](https://github.com/open-feature/go-sdk-contrib/commit/3f049ad34e93c3b9b9d4cf5a2e56f3777eb858e6))
* **deps:** update module github.com/open-feature/go-sdk to v1.8.0 ([#329](https://github.com/open-feature/go-sdk-contrib/issues/329)) ([c99b527](https://github.com/open-feature/go-sdk-contrib/commit/c99b52728bad9dce52bfb78a08ae5f4eea83a397))


### 🧹 Chore

* update to go-sdk 1.9.0 ([#404](https://github.com/open-feature/go-sdk-contrib/issues/404)) ([11fa3ab](https://github.com/open-feature/go-sdk-contrib/commit/11fa3aba065a6dd81caca30e76efc16fb64a25e3))

## [0.1.3](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.2...providers/launchdarkly/v0.1.3) (2023-08-21)


### 🐛 Bug Fixes

* **deps:** update golang.org/x/exp digest to d63ba01 ([#280](https://github.com/open-feature/go-sdk-contrib/issues/280)) ([6f7097f](https://github.com/open-feature/go-sdk-contrib/commit/6f7097f898029ceafec486d58f99f682423c7b7c))
* **deps:** update module github.com/open-feature/go-sdk to v1.5.1 ([#263](https://github.com/open-feature/go-sdk-contrib/issues/263)) ([c75ffd6](https://github.com/open-feature/go-sdk-contrib/commit/c75ffd6017689a86860dec92c1a1564b6145f0c9))
* **deps:** update module github.com/open-feature/go-sdk to v1.6.0 ([#289](https://github.com/open-feature/go-sdk-contrib/issues/289)) ([13eeb48](https://github.com/open-feature/go-sdk-contrib/commit/13eeb482ee3d69c5fb8100563501c2250b6454f1))
* lint correction on tests ([#276](https://github.com/open-feature/go-sdk-contrib/issues/276)) ([b972274](https://github.com/open-feature/go-sdk-contrib/commit/b972274655638dd09c90b5974a9f8aca0b04ca13))

## [0.1.2](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.1...providers/launchdarkly/v0.1.2) (2023-07-18)


### 🧹 Chore

* **main:** release providers/launchdarkly 0.1.2 ([#214](https://github.com/open-feature/go-sdk-contrib/issues/214)) ([5575ffd](https://github.com/open-feature/go-sdk-contrib/commit/5575ffdaa99775ebb30fb590f7d3e609c680bced))
* update module github.com/open-feature/go-sdk to v1.4.0 ([#223](https://github.com/open-feature/go-sdk-contrib/issues/223)) ([7c8ea46](https://github.com/open-feature/go-sdk-contrib/commit/7c8ea46e3e094f746dbf6d80ba6a1b606314e8d7))


### 🐛 Bug Fixes

* **deps:** update golang.org/x/exp digest to 613f0c0 ([#185](https://github.com/open-feature/go-sdk-contrib/issues/185)) ([529036e](https://github.com/open-feature/go-sdk-contrib/commit/529036e7168726873844c6e0338459f89e00dc08))
* **deps:** update module github.com/launchdarkly/go-server-sdk/v6 to v6.1.0 ([#186](https://github.com/open-feature/go-sdk-contrib/issues/186)) ([9f825cb](https://github.com/open-feature/go-sdk-contrib/commit/9f825cb7e612f7895322934259b02f2984e661e8))

## [0.1.2](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly/v0.1.1...providers/launchdarkly/v0.1.2) (2023-07-17)


### 🐛 Bug Fixes

* **deps:** update module github.com/launchdarkly/go-server-sdk/v6 to v6.1.0 ([#186](https://github.com/open-feature/go-sdk-contrib/issues/186)) ([9f825cb](https://github.com/open-feature/go-sdk-contrib/commit/9f825cb7e612f7895322934259b02f2984e661e8))


### 🧹 Chore

* update module github.com/open-feature/go-sdk to v1.4.0 ([#223](https://github.com/open-feature/go-sdk-contrib/issues/223)) ([7c8ea46](https://github.com/open-feature/go-sdk-contrib/commit/7c8ea46e3e094f746dbf6d80ba6a1b606314e8d7))

## [0.1.1](https://github.com/open-feature/go-sdk-contrib/compare/providers/launchdarkly-v0.1.0...providers/launchdarkly/v0.1.1) (2023-05-03)


### ✨ New Features

* **launchdarkly-provider:** Add provider ([#178](https://github.com/open-feature/go-sdk-contrib/issues/178)) ([487706e](https://github.com/open-feature/go-sdk-contrib/commit/487706ec09a85a000edae25abb79b0928262413c))
