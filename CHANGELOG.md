# Changelog

## [0.87.0](https://github.com/envrs/go-kit/compare/v0.86.0...v0.87.0) (2026-12-09)


### ⚠ BREAKING CHANGES

* **config:** ♻️ rewrite config with typed getters and hot reload

### Features

* **awsutil:** ☁️ migrate to aws-sdk-go-v2 ([d6702a4](https://github.com/envrs/go-kit/commit/d6702a4f76adbf52b7de075652d4fbdfb48e86b8))
* **cluster:** 🧩 partition migration status helpers ([6e1563d](https://github.com/envrs/go-kit/commit/6e1563de732ceecd36b0cf19c2a1cab0f7ecc85b))
* **cmd:** 🛠️ cdoc generator and histogram demo example ([c7d2098](https://github.com/envrs/go-kit/commit/c7d2098fe6bb0a55d09838a9376886bde403b2e5))
* **compress:** ⏱️ timeout options for compressors ([5c93734](https://github.com/envrs/go-kit/commit/5c93734776087b3fe446b464773125ef6a0a08d1))
* **config:** ♻️ rewrite config with typed getters and hot reload ([cd81307](https://github.com/envrs/go-kit/commit/cd8130782417847430120ca84e51fc148eb149f1))
* **context:** 🔀 MergedContext and signal notify helpers ([6e53553](https://github.com/envrs/go-kit/commit/6e5355398a546fc1d211a25a3f21e433ae7ad13b))
* **etcdwatcher:** 👁️ etcd key/prefix watch abstraction ([28cb4f5](https://github.com/envrs/go-kit/commit/28cb4f5994db7eedbcddb9ced789112b2a3ba64d))
* **filemanager:** 🗄️ OneLake/OSS managers, ranged downloads and S3 Select ([2eb9022](https://github.com/envrs/go-kit/commit/2eb902283166b1a71c5b7b149786ab4016e2c805))
* **googleutil:** 🔐 AWS federation and service account validation ([2486bf3](https://github.com/envrs/go-kit/commit/2486bf3f8fef087d0a7461d9f415c84fa45ac6a6))
* **httputil:** 🌐 configurable HTTP client factory ([b5194d6](https://github.com/envrs/go-kit/commit/b5194d6e1d9b32ceb425a91dcf2f14669ca7d3c5))
* **iabparser:** 📄 IAB file format parser ([7622f33](https://github.com/envrs/go-kit/commit/7622f338a32f9814ea72209b010aacdcc2d3a2d4))
* **jsonparser:** 🔍 switchable JSON parser backends ([1045ab8](https://github.com/envrs/go-kit/commit/1045ab8810c0b90de3fb960d724eed46fa8f4dd9))
* **jsonrs:** 📦 JSON round-trip helpers with pluggable backends ([181e43f](https://github.com/envrs/go-kit/commit/181e43f6916dd735c1c694436410c03ffbc00328))
* **kafkaclient:** 📨 producer BatchBytes and errors.AsType cleanup ([b645d62](https://github.com/envrs/go-kit/commit/b645d62350a587e811b2eb4442dfda85473be176))
* **lcs:** 📏 longest common subsequence helper ([44acb44](https://github.com/envrs/go-kit/commit/44acb449680e84f9eb81b62fdb8c85587ddcdbc1))
* **logger:** 🧾 NewIntSliceField and config API migration ([d1b5c36](https://github.com/envrs/go-kit/commit/d1b5c366972b242c90233ad10fe96caeb0067437))
* **maputil:** 🗺️ nested map lookup and read-only map ([406189f](https://github.com/envrs/go-kit/commit/406189fbadbbf0a16c40085c83b93ed2a91e9bbd))
* **maxprocs:** 🔥 hot-reloadable max procs with file watching ([4aa7e4f](https://github.com/envrs/go-kit/commit/4aa7e4f48cb72ac99a7c5f83f0520b2a75e29a4f))
* **mem:** 🧠 memory limit helpers and cgroup cleanup ([d9ae3cf](https://github.com/envrs/go-kit/commit/d9ae3cfbc28b0b6a4f1022024f7553eae260ad8b))
* migrate analytics, sqlconnect, sql-tunnels and transformer helpers into go-kit ([c888f4a](https://github.com/envrs/go-kit/commit/c888f4aca9593113f63ef53000ef09a9aeb68a42))
* **netutil:** 🌍 IP range helpers ([8165ae8](https://github.com/envrs/go-kit/commit/8165ae871af9a835dc1b6ba1632409c08427f01f))
* **observability:** 🏷️ observability label helpers ([85badca](https://github.com/envrs/go-kit/commit/85badca8887004bf1a1ee89c833b9a4ab4d60181))
* **partmap:** 🧭 partition-to-node mapping ([ac0a4ae](https://github.com/envrs/go-kit/commit/ac0a4aec49e4070299540077fab4e83352ebbd7c))
* **retryablehttp:** 🔁 retryable HTTP client with backoff ([1965765](https://github.com/envrs/go-kit/commit/196576596a708996042ac214589c5519b5c68f4f))
* **stats:** 📊 exponential histograms, otel rework and new collectors ([a73e716](https://github.com/envrs/go-kit/commit/a73e7166777e6771f2d718786e9181fcc609f018))
* **sync:** 🚦 EagerGroup, OnceEvery, DoWithTimeout and limiter sleep ([8c9eace](https://github.com/envrs/go-kit/commit/8c9eace4d6aad327523a1e48ce633aad71eb3e2c))
* **testhelper:** 🧪 new docker resources and helper updates ([b954970](https://github.com/envrs/go-kit/commit/b95497006b7a4220af1fd7df2c60b376a3683d65))
* **trie:** 🌳 prefix trie data structure ([bbcaf5f](https://github.com/envrs/go-kit/commit/bbcaf5f68aa6d4f6a2ae5e67b9027f6cfb0e4274))


### Bug Fixes

* auth release-please.yaml ([4dd3933](https://github.com/envrs/go-kit/commit/4dd3933cc963ca163b2e59b6ba469ff357c2ecd3))
* **filemanager:** fall back to region hint when bucket region lookup fails ([f3b3ebf](https://github.com/envrs/go-kit/commit/f3b3ebf7a501f40025000976db09a9368689289c))
* secret-scan.yaml ([ca02393](https://github.com/envrs/go-kit/commit/ca02393f7359939fb33f20bca19448b764458250))


### Miscellaneous

* clean up sqlbuilder module and cover nested modules in make targets ([fc7adaa](https://github.com/envrs/go-kit/commit/fc7adaa81c9e486b341285125e58a85fea304eea))
* **deps:** ⬆️ bump Go to 1.26 and upgrade dependencies ([e723355](https://github.com/envrs/go-kit/commit/e7233554aa53883ea8e36ce18baa80c55d62de36))
* flatten observability/go into observability ([d3d2277](https://github.com/envrs/go-kit/commit/d3d2277753c032a36669bc73b3ae2e8b794f8edb))
* flatten schemas/sqlconnect trees and consolidate cmd tools ([15c4bfd](https://github.com/envrs/go-kit/commit/15c4bfd5216daecf8cdaa6255964d8d6a087bfd0))
* flatten transformer/go into transformer ([60537d4](https://github.com/envrs/go-kit/commit/60537d4e53739bdfd6e70e05710ccc07ca7aa285))
* fold sqlbuilder into the root go-kit module ([d6ca65e](https://github.com/envrs/go-kit/commit/d6ca65e68bc7bbad4e8d33dcfd362e72ce441faa))
* fold sqlconnect into the root go-kit module ([5c69597](https://github.com/envrs/go-kit/commit/5c695977e7b95c2ca6160a7437ac78b1e0ea1034))
* replace goqu dialects with in-house sqlbuilder module ([c617f38](https://github.com/envrs/go-kit/commit/c617f386fb68c75e41e046113da97468b7af491d))
