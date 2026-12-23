# Changelog

## [0.3.6](https://github.com/Goloom-App/goloom/compare/v0.3.5...v0.3.6) (2026-12-21)


### Features

* **instagram:** schedule single-photo feed posts ([#271](https://github.com/Goloom-App/goloom/issues/271)) ([76cc851](https://github.com/Goloom-App/goloom/commit/76cc851777412df52693a13a5153b560cd196444))

## [0.3.5](https://github.com/Goloom-App/goloom/compare/v0.3.4...v0.3.5) (2026-12-20)


### Bug Fixes

* **ai:** avoid duplicate v1 in provider URLs ([542e606](https://github.com/Goloom-App/goloom/commit/542e606bdfeeaa5e6e5bb6e80ddfb037b56ce36d))
* **ai:** show failed generator jobs ([542e606](https://github.com/Goloom-App/goloom/commit/542e606bdfeeaa5e6e5bb6e80ddfb037b56ce36d))
* **api:** clear template media exclusions on patch ([542e606](https://github.com/Goloom-App/goloom/commit/542e606bdfeeaa5e6e5bb6e80ddfb037b56ce36d))
* **deps:** patch Go and x/net ([#269](https://github.com/Goloom-App/goloom/issues/269)) ([d22a20e](https://github.com/Goloom-App/goloom/commit/d22a20eee6e0bbd68fa4fcc047524a9241680d07))
* **deps:** update frontend non-major dependencies ([#256](https://github.com/Goloom-App/goloom/issues/256)) ([9c87a5b](https://github.com/Goloom-App/goloom/commit/9c87a5b02deef785f63f4deeddb0fe2458341b34))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.22.0 ([#259](https://github.com/Goloom-App/goloom/issues/259)) ([49fc977](https://github.com/Goloom-App/goloom/commit/49fc9776f2da106d1b53c4314670b7d3cd059730))
* **deps:** update module github.com/google/jsonschema-go to v0.4.4 ([#264](https://github.com/Goloom-App/goloom/issues/264)) ([e44876a](https://github.com/Goloom-App/goloom/commit/e44876a934f4679783c66efaafad522cac94ff21))
* **deps:** update module github.com/mmcdole/gofeed to v1.7.0 ([#262](https://github.com/Goloom-App/goloom/issues/262)) ([9a0773e](https://github.com/Goloom-App/goloom/commit/9a0773e90686d211a257729617ed6dd304822093))
* **deps:** update module github.com/mmcdole/gofeed to v2 ([#270](https://github.com/Goloom-App/goloom/issues/270)) ([883f179](https://github.com/Goloom-App/goloom/commit/883f179c17776ea347ac7cacb48a3432a2636454))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.1 ([#263](https://github.com/Goloom-App/goloom/issues/263)) ([85252dd](https://github.com/Goloom-App/goloom/commit/85252ddbd7cf3adc9942c98493d363f2ba8ac684))
* **deps:** update module modernc.org/sqlite to v1.64.0 ([#257](https://github.com/Goloom-App/goloom/issues/257)) ([6c79687](https://github.com/Goloom-App/goloom/commit/6c7968799532d152fd3f219e80d86aca87f2b161))
* **scheduler:** cancel blocked post handoffs ([542e606](https://github.com/Goloom-App/goloom/commit/542e606bdfeeaa5e6e5bb6e80ddfb037b56ce36d))

## [0.3.4](https://github.com/Goloom-App/goloom/compare/v0.3.3...v0.3.4) (2026-12-03)


### Features

* **mcp:** complete recurring draft workflow ([#253](https://github.com/Goloom-App/goloom/issues/253)) ([cd1d7a8](https://github.com/Goloom-App/goloom/commit/cd1d7a8ce1d151a645113c089dda512f93a2291e))


### Bug Fixes

* **calendar:** distinguish draft posts ([#252](https://github.com/Goloom-App/goloom/issues/252)) ([32e0bf4](https://github.com/Goloom-App/goloom/commit/32e0bf4a327e07dcf4ce434dccdf11c0cce2a6f3))
* **deps:** apply remaining Renovate updates ([#248](https://github.com/Goloom-App/goloom/issues/248)) ([277a677](https://github.com/Goloom-App/goloom/commit/277a6773c174654684d53c65a4da59d48d418443))
* **deps:** integrate Renovate updates ([#242](https://github.com/Goloom-App/goloom/issues/242)) ([9e32b56](https://github.com/Goloom-App/goloom/commit/9e32b5639efb81ade403228bf0d179a40dc9dc19))

## [0.3.3](https://github.com/Goloom-App/goloom/compare/v0.3.2...v0.3.3) (2026-10-26)


### Features

* show replies of published Mastodon/Friendica posts ([#220](https://github.com/Goloom-App/goloom/issues/220)) ([93c265e](https://github.com/Goloom-App/goloom/commit/93c265ebc44b8b2f0e653852419d89dd43627692))


### Bug Fixes

* **deps:** require Go 1.26.10 for crypto/x509 fix ([#218](https://github.com/Goloom-App/goloom/issues/218)) ([301416a](https://github.com/Goloom-App/goloom/commit/301416a02258ba38b404f6fefe58013835ce7a7f))
* **deps:** update module golang.org/x/sync to v0.24.0 ([#221](https://github.com/Goloom-App/goloom/issues/221)) ([752bdc7](https://github.com/Goloom-App/goloom/commit/752bdc7beafc129f778071f72575b28b51966344))
* **deps:** update module modernc.org/sqlite to v1.61.0 ([#216](https://github.com/Goloom-App/goloom/issues/216)) ([20459ac](https://github.com/Goloom-App/goloom/commit/20459ac18e57f470e212ddd31f6acf8797d81782))
* **frontend:** reset post thread toggle when switching posts ([64262c3](https://github.com/Goloom-App/goloom/commit/64262c35a5a238a1a16e40a94203e3c5a29c24a1))
* **provider:** guard thread fetch redirects and dial ([64262c3](https://github.com/Goloom-App/goloom/commit/64262c35a5a238a1a16e40a94203e3c5a29c24a1))

## [0.3.2](https://github.com/Goloom-App/goloom/compare/v0.3.1...v0.3.2) (2026-10-19)


### Features

* **ai:** save edited posts as style examples ([#205](https://github.com/Goloom-App/goloom/issues/205)) ([32f06bb](https://github.com/Goloom-App/goloom/commit/32f06bbeaf95ac3bec52faf1ffa17693981c4710))
* **ai:** select automation knowledge sources ([#202](https://github.com/Goloom-App/goloom/issues/202)) ([2d5ee0f](https://github.com/Goloom-App/goloom/commit/2d5ee0f330ab3f5b7876910fbd69fc80dca814a5))
* **audit:** widen actions and collapse wrapping details ([#209](https://github.com/Goloom-App/goloom/issues/209)) ([297cf8c](https://github.com/Goloom-App/goloom/commit/297cf8cfdd063eabede61d38a6e4857756ff32cd))
* **teams:** split settings into role-aware tabs ([#208](https://github.com/Goloom-App/goloom/issues/208)) ([aedea94](https://github.com/Goloom-App/goloom/commit/aedea942b8872d22016ae3b725e2545a7d0ffee8))

## [0.3.1](https://github.com/Goloom-App/goloom/compare/v0.3.0...v0.3.1) (2026-10-18)


### Features

* **automation:** preview AI output without publishing ([#198](https://github.com/Goloom-App/goloom/issues/198)) ([921a1f1](https://github.com/Goloom-App/goloom/commit/921a1f133e61f854478dd30329ad82887675323a)), closes [#161](https://github.com/Goloom-App/goloom/issues/161)
* **chart:** add optional NetworkPolicy ([e0067d4](https://github.com/Goloom-App/goloom/commit/e0067d42fecb3c0389efbe845ca3fa925e9b6268))
* **chart:** disable service account token automount ([e0067d4](https://github.com/Goloom-App/goloom/commit/e0067d42fecb3c0389efbe845ca3fa925e9b6268))
* **chat:** ground campaign and automation editors ([#197](https://github.com/Goloom-App/goloom/issues/197)) ([98216a1](https://github.com/Goloom-App/goloom/commit/98216a134d65871d648a7fe9ec1fb77e796efbde))
* **composer:** preview and selectively apply AI edits ([#201](https://github.com/Goloom-App/goloom/issues/201)) ([5e07d89](https://github.com/Goloom-App/goloom/commit/5e07d890f63ac00f0da2c54ef457595724f0e671))
* **rss:** configure editorial goal and desired length ([#199](https://github.com/Goloom-App/goloom/issues/199)) ([ca1d768](https://github.com/Goloom-App/goloom/commit/ca1d7689e3bbf120383d19eddfa728ea2b51a6d7))
* **rss:** enrich thin feed items from linked articles ([#194](https://github.com/Goloom-App/goloom/issues/194)) ([c5b1be4](https://github.com/Goloom-App/goloom/commit/c5b1be417c912b322114658716bfc9e1e5267b28)), closes [#180](https://github.com/Goloom-App/goloom/issues/180)
* **teams:** make invite links explicit and shareable ([#192](https://github.com/Goloom-App/goloom/issues/192)) ([edfa357](https://github.com/Goloom-App/goloom/commit/edfa357d4f20f48da3756de76440c325462148b8)), closes [#186](https://github.com/Goloom-App/goloom/issues/186)
* **teams:** move Add Member into Members header ([#196](https://github.com/Goloom-App/goloom/issues/196)) ([c5c2839](https://github.com/Goloom-App/goloom/commit/c5c283966ab34757d2679594d8520f6f7a24a802)), closes [#185](https://github.com/Goloom-App/goloom/issues/185)
* **teams:** remove duplicate settings header card ([#193](https://github.com/Goloom-App/goloom/issues/193)) ([ebacb12](https://github.com/Goloom-App/goloom/commit/ebacb12d5a29d2418c808e4a8828fdcdf9ce323c)), closes [#187](https://github.com/Goloom-App/goloom/issues/187)
* **teams:** show user pictures in member rows ([#195](https://github.com/Goloom-App/goloom/issues/195)) ([902e689](https://github.com/Goloom-App/goloom/commit/902e689d6caac9e3572bd2e9c95f4cb15331fe6a)), closes [#188](https://github.com/Goloom-App/goloom/issues/188)


### Bug Fixes

* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.6 ([#189](https://github.com/Goloom-App/goloom/issues/189)) ([2926f5c](https://github.com/Goloom-App/goloom/commit/2926f5cc0a07b81f06188107557248f122f2164a))


### Performance Improvements

* **ci:** shard Playwright E2E tests ([#200](https://github.com/Goloom-App/goloom/issues/200)) ([8bcdbb0](https://github.com/Goloom-App/goloom/commit/8bcdbb064621ebd4feb4c475ba0c132f0ea05ef0))

## [0.3.0](https://github.com/Goloom-App/goloom/compare/v0.2.9...v0.3.0) (2026-10-17)


### ⚠ BREAKING CHANGES

* **auth:** require full authority for member, admin, account and AI config routes
* **ai:** keep draft-only tokens from scheduling through AI drafts and jobs
* **auth:** enforce token scopes on every route
* **auth:** refuse restricted API tokens for browser session login
* **ai:** guard AI provider config against key leak and SSRF ([#130](https://github.com/Goloom-App/goloom/issues/130))

### Features

* **chat:** ground AI chat requests in the focused post ([d7e3f92](https://github.com/Goloom-App/goloom/commit/d7e3f927df82523973c7c5878e950c8b701de24e))


### Bug Fixes

* **agenttools:** bind chat post changes to the active team ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **agenttools:** describe focused posts by identity only ([d7e3f92](https://github.com/Goloom-App/goloom/commit/d7e3f927df82523973c7c5878e950c8b701de24e))
* **ai-chat:** confirm post changes and harden fetched content ([#134](https://github.com/Goloom-App/goloom/issues/134)) ([d33c042](https://github.com/Goloom-App/goloom/commit/d33c042c1222b67abf95b5fdaf107a7b8b4331b9))
* **ai-chat:** keep tool results in history and bound it ([#138](https://github.com/Goloom-App/goloom/issues/138)) ([4880fcf](https://github.com/Goloom-App/goloom/commit/4880fcf1c92ce295bb00990cbca9844a92943eee))
* **ai:** ask for a teaser when an RSS item has no body ([a65cfa9](https://github.com/Goloom-App/goloom/commit/a65cfa9e53e68a1fe1cf8e8411eb9edc58bea974))
* **ai:** claim AI job completion atomically to prevent duplicate posts ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **ai:** consistent prompt constraints with social-media defaults ([#131](https://github.com/Goloom-App/goloom/issues/131)) ([81e21b7](https://github.com/Goloom-App/goloom/commit/81e21b7a65c89d71ff72fe1eae492df1b3ede525))
* **ai:** enable team AI after provider setup ([#117](https://github.com/Goloom-App/goloom/issues/117)) ([27266ab](https://github.com/Goloom-App/goloom/commit/27266abd59b558b270e8c429940d1820f61fcdde))
* **ai:** enforce team boundaries and server-owned automation context ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **ai:** fail automation jobs queued before the origin migration ([b279acd](https://github.com/Goloom-App/goloom/commit/b279acd8bbe98d582f7a22ab5805aed01b5dbd55))
* **ai:** fall back to the template when AI output fails validation ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **ai:** guard AI provider config against key leak and SSRF ([#130](https://github.com/Goloom-App/goloom/issues/130)) ([19c9d29](https://github.com/Goloom-App/goloom/commit/19c9d291ccce63233495b61745c55ad91814659b))
* **aijobs:** close job lifecycle gaps ([#137](https://github.com/Goloom-App/goloom/issues/137)) ([00ea7be](https://github.com/Goloom-App/goloom/commit/00ea7be1d2b19c4d64c824c89b5d750c13f1add5))
* **ai:** keep Composer optimize from auto-publishing ([767bd75](https://github.com/Goloom-App/goloom/commit/767bd7581a4b38e31cff58ec27aabdc3e21aaa6e))
* **ai:** keep draft-only tokens from scheduling through AI drafts and jobs ([d464c17](https://github.com/Goloom-App/goloom/commit/d464c17d889de11ddf0103633cb0b00aa92b0800))
* **ai:** keep RSS automation metadata out of prompts ([a65cfa9](https://github.com/Goloom-App/goloom/commit/a65cfa9e53e68a1fe1cf8e8411eb9edc58bea974))
* **ai:** let RSS posts follow their source ([a65cfa9](https://github.com/Goloom-App/goloom/commit/a65cfa9e53e68a1fe1cf8e8411eb9edc58bea974))
* **ai:** make AI job cancellation conditional and idempotent ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **ai:** reject client-supplied automation metadata on ai-trigger ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **ai:** reject foreign target accounts on AI auto-publish ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **ai:** share voice prompt preparation with preview ([2d2ae8e](https://github.com/Goloom-App/goloom/commit/2d2ae8eb6787e9772506f0fd1038cae1ae1750a6))
* **ai:** take the character limit from the selected primary account ([2d2ae8e](https://github.com/Goloom-App/goloom/commit/2d2ae8eb6787e9772506f0fd1038cae1ae1750a6))
* **ai:** validate and audit team AI settings endpoints ([#133](https://github.com/Goloom-App/goloom/issues/133)) ([fbeab76](https://github.com/Goloom-App/goloom/commit/fbeab76f29cf18b21b309667a842cad628cfb628))
* **audit:** commit state changes with durable audit evidence ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **audit:** complete team activity across REST, MCP and chat ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **audit:** enforce read scope and exclude sensitive event data ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **audit:** preserve actor identity and source correlations ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **auth:** cap API token management authority ([38b115d](https://github.com/Goloom-App/goloom/commit/38b115d0cb10f5440a8f185900cffccafa9b2216))
* **auth:** enforce token scopes on every route ([d464c17](https://github.com/Goloom-App/goloom/commit/d464c17d889de11ddf0103633cb0b00aa92b0800))
* **auth:** hide unmanageable tokens from restricted callers ([38b115d](https://github.com/Goloom-App/goloom/commit/38b115d0cb10f5440a8f185900cffccafa9b2216))
* **auth:** keep child tokens from outliving their parent token ([38b115d](https://github.com/Goloom-App/goloom/commit/38b115d0cb10f5440a8f185900cffccafa9b2216))
* **auth:** refuse restricted API tokens for browser session login ([38b115d](https://github.com/Goloom-App/goloom/commit/38b115d0cb10f5440a8f185900cffccafa9b2216))
* **auth:** require full authority for member, admin, account and AI config routes ([d464c17](https://github.com/Goloom-App/goloom/commit/d464c17d889de11ddf0103633cb0b00aa92b0800))
* **auth:** require read scope for GET routes ([d464c17](https://github.com/Goloom-App/goloom/commit/d464c17d889de11ddf0103633cb0b00aa92b0800))
* **auth:** restrict user-wide push subscriptions to unbound tokens ([d464c17](https://github.com/Goloom-App/goloom/commit/d464c17d889de11ddf0103633cb0b00aa92b0800))
* **automation:** expose template fallbacks after failed AI submissions ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **automation:** make callbacks, imports and recurring retries idempotent ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **automation:** show template fallbacks on posts with reason and job ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **chat:** stop sending detached composer context ([982969c](https://github.com/Goloom-App/goloom/commit/982969cf7d5f46fb713dc1a6b4274875f72448c1))
* **composer:** discard stale editor loads after draft or team change ([a3f0096](https://github.com/Goloom-App/goloom/commit/a3f0096fd9e78658c8fab0434a4dce1fcd6fed37))
* **composer:** drop stale AI results for other drafts and teams ([a3f0096](https://github.com/Goloom-App/goloom/commit/a3f0096fd9e78658c8fab0434a4dce1fcd6fed37))
* **composer:** keep user account overrides on AI refine ([a3f0096](https://github.com/Goloom-App/goloom/commit/a3f0096fd9e78658c8fab0434a4dce1fcd6fed37))
* **composer:** surface scheduling errors ([#113](https://github.com/Goloom-App/goloom/issues/113)) ([614ad48](https://github.com/Goloom-App/goloom/commit/614ad48471d1d093abc23075fd95e40e8580d5c1))
* **deps:** update module github.com/mmcdole/gofeed to v1.5.0 ([#109](https://github.com/Goloom-App/goloom/issues/109)) ([fcf9e10](https://github.com/Goloom-App/goloom/commit/fcf9e1051747886e208a8df00a58411596826ffc))
* **deps:** update module modernc.org/sqlite to v1.60.1 ([#112](https://github.com/Goloom-App/goloom/issues/112)) ([691e0ee](https://github.com/Goloom-App/goloom/commit/691e0ee02b2c70357298d28a680dc8f977a8a429))
* **generator:** keep completed job targets, variants and schedule ([982969c](https://github.com/Goloom-App/goloom/commit/982969cf7d5f46fb713dc1a6b4274875f72448c1))
* **profile:** reset brand profile form when switching teams ([982969c](https://github.com/Goloom-App/goloom/commit/982969cf7d5f46fb713dc1a6b4274875f72448c1))
* **publish:** persist outcomes without replaying publication ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **recurring:** preserve visibility and media in AI jobs ([b279acd](https://github.com/Goloom-App/goloom/commit/b279acd8bbe98d582f7a22ab5805aed01b5dbd55))
* **recurring:** reject media from other teams in recurring AI jobs ([b279acd](https://github.com/Goloom-App/goloom/commit/b279acd8bbe98d582f7a22ab5805aed01b5dbd55))
* **rss:** commit post, marker and feed counter atomically ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **rss:** count in-flight AI items toward the daily limit ([758c312](https://github.com/Goloom-App/goloom/commit/758c31239ef9d1e994a5707070ddfb4858bd6b19))
* **rss:** enforce the daily limit atomically across replicas ([758c312](https://github.com/Goloom-App/goloom/commit/758c31239ef9d1e994a5707070ddfb4858bd6b19))
* **rss:** keep deleted RSS imports from reappearing ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **rss:** reclaim orphaned RSS reservations by lease ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **rss:** redact RSS item keys in logs ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **rss:** retry RSS AI items whose post was never created ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **rss:** show exhausted RSS items on feeds ([14e7852](https://github.com/Goloom-App/goloom/commit/14e78521fab21793c4aeca2459421d5d0f0b973c))
* **scheduler:** refuse posts whose targets belong to another team ([caa085b](https://github.com/Goloom-App/goloom/commit/caa085be9ea232aa88cfd53335816e8b21037f21))
* **sidebar:** keep team menu scrollable with many teams ([982969c](https://github.com/Goloom-App/goloom/commit/982969cf7d5f46fb713dc1a6b4274875f72448c1))
* **sqlite:** prevent writer conflicts and enforce connection settings ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **ui:** distinguish audit errors and discard stale team responses ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **ui:** refresh audit activity and filter historical actions ([2f77768](https://github.com/Goloom-App/goloom/commit/2f7776865f5c6e17e60fe51a677d0e2860ecf635))
* **website:** use supported Starlight description ([#119](https://github.com/Goloom-App/goloom/issues/119)) ([89ae46a](https://github.com/Goloom-App/goloom/commit/89ae46a3ac79effeb90145f5deb3acdc2fd07cfd))


### Performance Improvements

* **ai:** budget knowledge base and cache prompts ([#136](https://github.com/Goloom-App/goloom/issues/136)) ([910361d](https://github.com/Goloom-App/goloom/commit/910361d53d85b32376ef8e733fc21cb3679cc6c5))

## [0.2.9](https://github.com/Goloom-App/goloom/compare/v0.2.8...v0.2.9) (2026-09-27)


### Features

* **review:** notify editors about new reviews ([#104](https://github.com/Goloom-App/goloom/issues/104)) ([c798a66](https://github.com/Goloom-App/goloom/commit/c798a66fa04797fb4f78ba5077ef319f282b7769))


### Bug Fixes

* **deps:** update dependency @astrojs/starlight to ^0.42.0 ([#92](https://github.com/Goloom-App/goloom/issues/92)) ([78fffd0](https://github.com/Goloom-App/goloom/commit/78fffd08cd5c3a1b3f9dfd7883ede12e7896cd27))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.21.0 ([#91](https://github.com/Goloom-App/goloom/issues/91)) ([f2bfa1d](https://github.com/Goloom-App/goloom/commit/f2bfa1d89e5056fae535926905800c5d1e2062be))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.5 ([#97](https://github.com/Goloom-App/goloom/issues/97)) ([ce8c51f](https://github.com/Goloom-App/goloom/commit/ce8c51fe66f402458daf585de3d74a07a882b7c8))
* **deps:** update module github.com/jackc/pgx/v5 to v5.11.0 ([#98](https://github.com/Goloom-App/goloom/issues/98)) ([7564193](https://github.com/Goloom-App/goloom/commit/7564193821a5c48e692da4cc5d9c959799fb1ea8))
* **deps:** update module github.com/mmcdole/gofeed to v1.4.2 ([#89](https://github.com/Goloom-App/goloom/issues/89)) ([79f4e8a](https://github.com/Goloom-App/goloom/commit/79f4e8abb14d73f1ec5ea92e15ad7bdd9d8548d9))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.8.0 ([#99](https://github.com/Goloom-App/goloom/issues/99)) ([416dafa](https://github.com/Goloom-App/goloom/commit/416dafa3f35a2168bb9fcfea2f2b5a6ec9ce82db))
* **deps:** update module github.com/puerkitobio/goquery to v1.13.0 ([#90](https://github.com/Goloom-App/goloom/issues/90)) ([28f1fbf](https://github.com/Goloom-App/goloom/commit/28f1fbf3fee14f2d8cd64c614e5c8ef87d568adb))
* **deps:** update module golang.org/x/oauth2 to v0.37.0 ([#100](https://github.com/Goloom-App/goloom/issues/100)) ([1dda24a](https://github.com/Goloom-App/goloom/commit/1dda24a7f280a6546eea9d6e2ff85cf8d2ca29b4))
* **deps:** update module golang.org/x/time to v0.16.0 ([#103](https://github.com/Goloom-App/goloom/issues/103)) ([104a389](https://github.com/Goloom-App/goloom/commit/104a38998911942021af5085eba1f0a4bfa0853c))
* **deps:** update module modernc.org/sqlite to v1.59.0 ([#82](https://github.com/Goloom-App/goloom/issues/82)) ([88948dc](https://github.com/Goloom-App/goloom/commit/88948dc857129b794bd8e42fae269e8df1847df9))
* **review-queue:** atomic stale-safe review transition ([#102](https://github.com/Goloom-App/goloom/issues/102)) ([9fc2a21](https://github.com/Goloom-App/goloom/commit/9fc2a21895d16a042a5e67128fca74fb75e1fa59))

## [0.2.8](https://github.com/Goloom-App/goloom/compare/v0.2.7...v0.2.8) (2026-08-16)


### Bug Fixes

* **deps:** update frontend non-major dependencies ([#74](https://github.com/Goloom-App/goloom/issues/74)) ([a36afb0](https://github.com/Goloom-App/goloom/commit/a36afb0e20ce782ebced1cf1430621335d86b5c0))
* **deps:** update module github.com/mmcdole/gofeed to v1.4.1 ([#84](https://github.com/Goloom-App/goloom/issues/84)) ([26eab21](https://github.com/Goloom-App/goloom/commit/26eab21965952a8ca01b28edcf77764130f5fdf9))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.7.0 ([#77](https://github.com/Goloom-App/goloom/issues/77)) ([4c051d5](https://github.com/Goloom-App/goloom/commit/4c051d5e86a0f2610a4a1f1ba3feaf54bcbed47a))
* **deps:** update module modernc.org/sqlite to v1.55.0 ([#76](https://github.com/Goloom-App/goloom/issues/76)) ([ca715f8](https://github.com/Goloom-App/goloom/commit/ca715f85e9162a1481bf47ef0395a83489d666fb))
* **recurring:** constrain horizon regenerate ([#73](https://github.com/Goloom-App/goloom/issues/73)) ([6e2dfef](https://github.com/Goloom-App/goloom/commit/6e2dfef261ce3ff4d32c8a4b6e022dfae759cc82))
* **recurring:** make "skip next" drop the round the user actually sees ([#83](https://github.com/Goloom-App/goloom/issues/83)) ([a554c52](https://github.com/Goloom-App/goloom/commit/a554c523c51a1a5ffe684f19cfefc3267d485649))

## [0.2.7](https://github.com/Goloom-App/goloom/compare/v0.2.6...v0.2.7) (2026-07-24)


### Features

* **ui:** link the sidebar version to its own GitHub release too ([#72](https://github.com/Goloom-App/goloom/issues/72)) ([874cbde](https://github.com/Goloom-App/goloom/commit/874cbde8a15dd37a085d58d4cbb5f1f556a20d22))


### Bug Fixes

* **deps:** update frontend non-major dependencies ([#66](https://github.com/Goloom-App/goloom/issues/66)) ([51b3793](https://github.com/Goloom-App/goloom/commit/51b379350c2d8d303af82769c74c5f8e4cb7c098))
* **helm:** use Recreate strategy for any single-writer volume, not ju… ([#67](https://github.com/Goloom-App/goloom/issues/67)) ([b5bff19](https://github.com/Goloom-App/goloom/commit/b5bff1960c02846357b2a64f4980ad6b30cc155b))

## [0.2.6](https://github.com/Goloom-App/goloom/compare/v0.2.5...v0.2.6) (2026-07-23)


### Bug Fixes

* **ci:** pnpm setup via action-setup + bump off broken pnpm 11.12.0 ([#63](https://github.com/Goloom-App/goloom/issues/63)) ([b06992f](https://github.com/Goloom-App/goloom/commit/b06992f06d23e60cff93676e98c60b84e235fa8a))
* **deps:** bump golang.org/x/text to v0.39.0 for GO-2026-5970 ([fc832c7](https://github.com/Goloom-App/goloom/commit/fc832c748d23da0af934f3c04db3473666ac602c))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.20.0 ([5b173c4](https://github.com/Goloom-App/goloom/commit/5b173c426ed8b2db3346455c9e25b3e8910c081e))
* **deps:** update module github.com/mmcdole/gofeed to v1.4.0 ([7f41d11](https://github.com/Goloom-App/goloom/commit/7f41d110c13d1c236681552ac9a7f12ebb6e709d))
* **deps:** update module modernc.org/sqlite to v1.54.0 ([5f152a7](https://github.com/Goloom-App/goloom/commit/5f152a749c7b4f14fb6d2e148d59ee0a5a16e755))
* **scheduler:** don't advance edition counter when re-materializing ([61e92e8](https://github.com/Goloom-App/goloom/commit/61e92e8033272b7b3493dec946b966c6779643dc))

## [0.2.5](https://github.com/Goloom-App/goloom/compare/v0.2.4...v0.2.5) (2026-07-07)


### Features

* **ui:** show version and update hint in sidebar footer ([b94df4d](https://github.com/Goloom-App/goloom/commit/b94df4d80b50fd9f5dd7d042c0cf4406dfaa1c31))
* **website:** add GDPR privacy policy page ([eae447d](https://github.com/Goloom-App/goloom/commit/eae447d867ec310cce2e470e4e6239ec7daa15d3))
* **website:** tri-hue brand palette, self-hosted type, richer atmosphere ([90607c4](https://github.com/Goloom-App/goloom/commit/90607c427469ff1769a3569e4df2c690ca007b4c))

## [0.2.4](https://github.com/Goloom-App/goloom/compare/v0.2.3...v0.2.4) (2026-07-06)


### Bug Fixes

* **webui:** review queue edit for late drafts, preview sidebar, card layout ([9e437e7](https://github.com/Goloom-App/goloom/commit/9e437e70310063d09fd08565a50fb6f81c47fade))

## [0.2.3](https://github.com/Goloom-App/goloom/compare/v0.2.2...v0.2.3) (2026-07-05)


### Features

* **scheduler:** per-feed summary logging for rss imports ([a46f942](https://github.com/Goloom-App/goloom/commit/a46f9426b794dca0f421e7eff6f2cbb4795c16f3))


### Bug Fixes

* **api:** allowlist demo_seed in the post-creation guard ([dbd1797](https://github.com/Goloom-App/goloom/commit/dbd1797d84a58d19981f8ea0463911eff982542f))
* **deps:** update frontend non-major dependencies ([93d0faf](https://github.com/Goloom-App/goloom/commit/93d0faf3039d6b8065fb61398023f9c6f51b5ca9))
* **scheduler:** import rss items that appear in the feed after their pubDate ([afbcd27](https://github.com/Goloom-App/goloom/commit/afbcd27a436507f3cf8ce2da9a3cd92df743efc6))
* **webui:** persist the guided-tour flag on the user account ([e7c6325](https://github.com/Goloom-App/goloom/commit/e7c6325b0eefe130723690f7d4aea15f934a4837))

## [0.2.2](https://github.com/Goloom-App/goloom/compare/v0.2.1...v0.2.2) (2026-07-04)


### Features

* **website:** stalw.art-style feature showcase with demo-data screenshots ([29f3cac](https://github.com/Goloom-App/goloom/commit/29f3cacc9b5bd22101637e75c69f82802b2bab6e))

## [0.2.1](https://github.com/Goloom-App/goloom/compare/v0.2.0...v0.2.1) (2026-07-03)


### Bug Fixes

* **api:** register the proactive-settings routes ([b6fd54d](https://github.com/Goloom-App/goloom/commit/b6fd54d967b82900b31980577a494a31ab6b555c))
* **sqlite:** occurrence skip also suppresses the announcement post ([ed01c77](https://github.com/Goloom-App/goloom/commit/ed01c77029960da594704079ceba4233468211aa))

## [0.2.0](https://github.com/Goloom-App/goloom/compare/v0.1.3...v0.2.0) (2026-07-03)


### ⚠ BREAKING CHANGES

* **teams:** teams no longer carry is_personal / personal_for_user_id fields, and new users start without a team. Existing personal workspaces are migrated to regular teams (renamed after their owner) on first startup.

### Features

* **frontend:** guided platform tour after the first sign-in ([69dbbf3](https://github.com/Goloom-App/goloom/commit/69dbbf3dbc3fcf849afa1053ad211a9a547dbbf0))
* **frontend:** onboarding wizard for the first sign-in ([75f2bdd](https://github.com/Goloom-App/goloom/commit/75f2bdd15246c3f817095f616531ffbd8adedc28))
* **onboarding:** interactive guided tour and flash-free first sign-in ([cadac93](https://github.com/Goloom-App/goloom/commit/cadac93c9142e9bdab2595433a082aad973572de))
* **teams:** manage team invitations with shareable invite links ([ff61219](https://github.com/Goloom-App/goloom/commit/ff61219327abb728ed8964c438bca5036acc8eed))
* **teams:** retire personal workspaces, every team is a regular team ([1833782](https://github.com/Goloom-App/goloom/commit/18337826dd35396796c2f76c8b201721af0be2e8))


### Bug Fixes

* **posts:** count post length the way each platform does ([a68d869](https://github.com/Goloom-App/goloom/commit/a68d86981a2412a41928e6b1c8e98d0b40710d58)), closes [#22](https://github.com/Goloom-App/goloom/issues/22)

## [0.1.3](https://github.com/Goloom-App/goloom/compare/v0.1.2...v0.1.3) (2026-06-27)


### Features

* **admin:** inspect, retry and acknowledge failed publishes ([1db093b](https://github.com/Goloom-App/goloom/commit/1db093bb9af1b97c143ffb246474efbc8dca37b3))
* **helm:** add Kubernetes Helm chart + docs ([bc53f71](https://github.com/Goloom-App/goloom/commit/bc53f7132ec12a8e021a6e930f93165bc4e9391c))

## [0.1.2](https://github.com/Goloom-App/goloom/compare/v0.1.1...v0.1.2) (2026-06-26)


### Bug Fixes

* **deps:** update website non-major dependencies ([#15](https://github.com/Goloom-App/goloom/issues/15)) ([8281db0](https://github.com/Goloom-App/goloom/commit/8281db0e7682538289baa0ad280ca9994089155c))
* **teams:** wire up "Create team" in the sidebar selector ([95c3764](https://github.com/Goloom-App/goloom/commit/95c3764d4cf7b11585622e844287d1caabdb9c24))

## [0.1.1](https://github.com/Goloom-App/goloom/compare/v0.1.0...v0.1.1) (2026-06-26)


### Features

* **accounts:** card redesign + editable display name ([cb1e56c](https://github.com/Goloom-App/goloom/commit/cb1e56c3b75dd3b2ea8001801011876912bb1e8e))
* add reach curve to dashboard and follower counter to analytics ([fc11d47](https://github.com/Goloom-App/goloom/commit/fc11d4730d58473fb94dc4ff04f3db99c505b771))
* **admin:** add repair endpoint for future posted posts ([b9349e4](https://github.com/Goloom-App/goloom/commit/b9349e489f7c51d0d3e949f76eaacb636de35660))
* **admin:** log component filter and health-first status dashboard ([8a7f354](https://github.com/Goloom-App/goloom/commit/8a7f35416eaee0c6d861659d8f67763c6bb9820a)), closes [#68](https://github.com/Goloom-App/goloom/issues/68) [#69](https://github.com/Goloom-App/goloom/issues/69)
* **admin:** provider-aware Providers tab with instance health ([#98](https://github.com/Goloom-App/goloom/issues/98)) ([b97d22d](https://github.com/Goloom-App/goloom/commit/b97d22dbd1443b072adbe44c5532f30c684271f9))
* **admin:** reorganize admin into tabbed status and settings views ([38aa853](https://github.com/Goloom-App/goloom/commit/38aa8537f9aa95d443b60edc61bbc41e5a32a437))
* **agent:** context-driven composer revision + confirm-card E2E ([f152f9b](https://github.com/Goloom-App/goloom/commit/f152f9b96f0c802593756149600ff8c623d3a450))
* **agent:** expose follower growth + metric history tools ([d21e363](https://github.com/Goloom-App/goloom/commit/d21e363d39d438840f3f728effe2bdd353179464))
* **agent:** shared tool registry for MCP + in-app chat, view awareness ([a3af2ff](https://github.com/Goloom-App/goloom/commit/a3af2ff925d076decf0ed848812a60a234b585f1))
* **agent:** unify chat write tools with confirmation flow ([5caf4e1](https://github.com/Goloom-App/goloom/commit/5caf4e16ba90e708cbbb97681be4df291ebfa166))
* **ai-chat:** account-scoped composer revisions and robust overrides ([784235c](https://github.com/Goloom-App/goloom/commit/784235c56a252396fbe0e3f3bbb6a2f515e81044))
* **ai-profile:** editable writing rules and clean URL knowledge fetch ([f6b5a33](https://github.com/Goloom-App/goloom/commit/f6b5a33e6b2656762864df905f5f6d3fdd479975))
* **ai-service:** add ProfileAnalysisWorker with LLM style extraction ([84f1003](https://github.com/Goloom-App/goloom/commit/84f1003ff51775edc6f1cd14c9d2179f2a848493))
* **ai-service:** add provider-agnostic LLM adapter ([c668320](https://github.com/Goloom-App/goloom/commit/c668320697797127201e3e5e20bf60b4b52eb2b3))
* **ai-service:** implement Proactive Triggers with cron and RSS ([97f443e](https://github.com/Goloom-App/goloom/commit/97f443e1283e8b29a690abf5bb11e4664db91bbd))
* **ai-service:** implement Team Voice Engine and Campaign Auto-Pilot ([2a2cf0a](https://github.com/Goloom-App/goloom/commit/2a2cf0aa184eb23c0be6830f47ab66fac321b1cd))
* **ai-service:** scaffold FastAPI service with health endpoint ([a32c1b9](https://github.com/Goloom-App/goloom/commit/a32c1b902f527bdefb0ee648e185b04bb6999fc7))
* **ai-service:** scaffold FastAPI service with LLM adapter and prompt builder ([f533fc8](https://github.com/Goloom-App/goloom/commit/f533fc8a1c8adeadf38ea98a6542b0dcb4f7eab2))
* **ai-studio:** modernize wizard UI with stepper, toggles, and pills ([45c963d](https://github.com/Goloom-App/goloom/commit/45c963de0d3b8f4a9f51b8f74832d91d0b865c0b))
* **ai:** add cancel endpoint for stuck AI jobs ([6cc334c](https://github.com/Goloom-App/goloom/commit/6cc334cebfdc45507d86d443e3ca0472095b39c7))
* **ai:** add profile_analysis job type to Go models and TS types ([9b977ed](https://github.com/Goloom-App/goloom/commit/9b977ed459fe218bb75dfef5adf65e676f0ab042))
* **ai:** campaign formats and explicit source fields in generator ([7597560](https://github.com/Goloom-App/goloom/commit/759756063ab3cb86fd5f481e3b39dfda286c2e1d))
* **ai:** composer refine, generate edit, personal AI settings ([17ea247](https://github.com/Goloom-App/goloom/commit/17ea2479419c9c81ce7ec63c0beada1ae6b50091))
* **ai:** context-aware AI chat tied to the open composer ([#96](https://github.com/Goloom-App/goloom/issues/96)) ([a1577df](https://github.com/Goloom-App/goloom/commit/a1577df08d7dc380a93dd2abf7940641681c2d12))
* **ai:** emit per-call token/latency audit metrics ([e0f7e7f](https://github.com/Goloom-App/goloom/commit/e0f7e7f4dea724b5a9e346d58ec9415fcfef9bad))
* **ai:** flexible brand profile, anti-AI defaults, AI-assisted setup ([d09a026](https://github.com/Goloom-App/goloom/commit/d09a02661b42c1c16a8a4c5deb9c94d210cac134))
* **ai:** harden prompts against source prompt-injection ([4ba1d6f](https://github.com/Goloom-App/goloom/commit/4ba1d6f785576d3b2e0235ac036a6840fc72ce7c))
* **ai:** improve profile review, campaigns, and generation ([1dbd5a8](https://github.com/Goloom-App/goloom/commit/1dbd5a879887306c4c06b2a9d8f66eb20d3311be))
* **aijobs:** log AI job lifecycle so AI activity is captured ([5711cde](https://github.com/Goloom-App/goloom/commit/5711cded35acc09ee2493fb35019ccae16f12b55))
* **ai:** native Go AI engine and global chat assistant ([7fffc5b](https://github.com/Goloom-App/goloom/commit/7fffc5b43269e4cc24f6b000ac091bbb6b084539))
* **ai:** per-feed RSS prompts with accounts and tonality ([256c123](https://github.com/Goloom-App/goloom/commit/256c12315d0b5758dc764d6bdbfc57ced01c9cae))
* **ai:** redact PII from user requests before model calls ([c8a2caf](https://github.com/Goloom-App/goloom/commit/c8a2caf39ee3491046c9834f668a6d4b8879b7a1))
* **analytics:** admin metrics sync board and fix engagement pull ([59f26d0](https://github.com/Goloom-App/goloom/commit/59f26d0d13c2cf6ac8bf8106bca42834206703f6))
* **analytics:** hashtag insights cards and heatmap on accounts tab ([d39bca6](https://github.com/Goloom-App/goloom/commit/d39bca6db93910dbdcc76c2fd1598c8d5252ce5b))
* **analytics:** hashtag intelligence, activity heatmap and Bluesky rich text ([b48bbfb](https://github.com/Goloom-App/goloom/commit/b48bbfbf58d8b6e0f8a9fc4e6986e5794a5a30e2))
* **analytics:** multi-select account filter with dimmed deselected cards ([7718972](https://github.com/Goloom-App/goloom/commit/7718972641234fbf7e89e2a15a6515cc45bfea06)), closes [#80](https://github.com/Goloom-App/goloom/issues/80)
* **analytics:** redesign account cards with social-media metrics ([ce077fe](https://github.com/Goloom-App/goloom/commit/ce077fe1c8b2d6f2424ee7610c0cc403151cfc5b))
* **api:** add discovery endpoint for AI agent compatibility ([037d4a1](https://github.com/Goloom-App/goloom/commit/037d4a1c16650760377d04a298a62bf9fdac8301))
* **api:** auto-fetch page content for AI generator URLs ([5ed259d](https://github.com/Goloom-App/goloom/commit/5ed259d9f4ef12f305058226d773373e000d48e1))
* **api:** expand discovery for per-account post versions ([1c52902](https://github.com/Goloom-App/goloom/commit/1c52902fad6e505c5c0235159318e23e324f1982))
* **api:** partial PATCH for posts preserves versions on reschedule ([2017771](https://github.com/Goloom-App/goloom/commit/20177716b33beff785779aa2fb8f5ef21087a7c3))
* **audit:** per-team audit log attributing actions to member or API key ([e20267f](https://github.com/Goloom-App/goloom/commit/e20267f9dd45e6c1a8cf495ce75a7d3cb9d0b3f4))
* **audit:** record team-scoped API key revocation ([0b74dc3](https://github.com/Goloom-App/goloom/commit/0b74dc32ac885163ff6ff4c84c0c7bade532723c))
* **auth:** add API token scopes and AI feature flag middleware ([8946492](https://github.com/Goloom-App/goloom/commit/894649214f7af51683d218ae3a4631acf7230931))
* **auth:** granular API token scopes, team binding, and a token modal ([75284b0](https://github.com/Goloom-App/goloom/commit/75284b007054919e7878e9f2b1e6e900539cec6f)), closes [#81](https://github.com/Goloom-App/goloom/issues/81)
* **auth:** HttpOnly cookie sessions for the web UI ([93b8f8a](https://github.com/Goloom-App/goloom/commit/93b8f8ab88e8a9b8b2faa1b9d39c2ba2609ca15d))
* **auth:** OIDC-first login, dev-only backend override, identify web session ([8d9bae6](https://github.com/Goloom-App/goloom/commit/8d9bae61df04bc9e6574df576f1dbb1ec6645660))
* **automation:** RSS import in Go and review queue inbox ([e91b1c5](https://github.com/Goloom-App/goloom/commit/e91b1c53c6c420f0446ce45080ea7fea3ab23d86))
* **automation:** unified UI, recurring AI, remove proactive ([3873ac5](https://github.com/Goloom-App/goloom/commit/3873ac5e306e39dfada979100c67a2bfb8111649))
* **chat:** /clear new session + mute transient tool errors ([ad1efcc](https://github.com/Goloom-App/goloom/commit/ad1efccbf8133dcff68d41e2fe8627073509473c))
* **ci:** add Playwright E2E tests and Forgejo pipeline job ([143447d](https://github.com/Goloom-App/goloom/commit/143447dc14a08b3b2060d32db1d662039da3c009))
* **composer:** redesign composer UI and prepare Pixelfed support ([e6b61f5](https://github.com/Goloom-App/goloom/commit/e6b61f52bedf7fd02f2d9d2417f1d714946f494f))
* **composer:** slimmer mobile composer header and destinations ([1b6b819](https://github.com/Goloom-App/goloom/commit/1b6b819d4ae0a2e4daa6d7f75dc3d974fc27714a))
* configurable automation titles and AI-generated post titles ([0684ba2](https://github.com/Goloom-App/goloom/commit/0684ba21390788f320b02a4b9c35cfd318b6fa59))
* **deploy:** add ai-service to docker-compose-traefik ([f42fef3](https://github.com/Goloom-App/goloom/commit/f42fef380c4bfa1aa7ecaebc2a321a98ef265761))
* **frontend:** add AI TypeScript types and OpenAPI skeleton ([3b2f661](https://github.com/Goloom-App/goloom/commit/3b2f661cef8ecc9eed19fa6b0c0a3d28cce62ded))
* **i18n:** add shared locales and migrate UI to i18next ([bae78dc](https://github.com/Goloom-App/goloom/commit/bae78dc96b39f8823cf8c0202ef2fedab3066101))
* **i18n:** load locales dynamically so new languages need no code change ([741e1bf](https://github.com/Goloom-App/goloom/commit/741e1bf43b78fb6df9f5e729eb37bf802a74e376))
* import external posts for team analytics monitoring ([2e63b0f](https://github.com/Goloom-App/goloom/commit/2e63b0f48c4fa2daca8326b77191af2cbc799ff0))
* improve dashboard and analytics with growth trends and tabbed view ([a2b41b9](https://github.com/Goloom-App/goloom/commit/a2b41b9be71d7474171d6179c22a06b6f068fda7))
* **logging:** add log persistence and admin log viewer ([92072a6](https://github.com/Goloom-App/goloom/commit/92072a6cebc3b9ef4aef629ea6f36a26bec829f8))
* **mcp:** add MCP server for AI agent integration ([7784dca](https://github.com/Goloom-App/goloom/commit/7784dca487299dc4c7b502095b666befd9b9fe09))
* **mcp:** audit + info logging for agent actions ([9d99860](https://github.com/Goloom-App/goloom/commit/9d9986039637b1326f0ef83ad2c9b4235e08c0f0))
* **mcp:** get_analytics_timeslots tool for best-time-to-post analysis ([051d215](https://github.com/Goloom-App/goloom/commit/051d215054810a5d81667df3223fbfad78fab38f)), closes [#82](https://github.com/Goloom-App/goloom/issues/82)
* **media:** rename, search, and lightbox preview in the media library ([f0cf41f](https://github.com/Goloom-App/goloom/commit/f0cf41f769c2db32b816efdb8e37eb480729c773)), closes [#84](https://github.com/Goloom-App/goloom/issues/84)
* optimize RAM usage with AIContext limits, slice pre-allocation, and pagination ([8e0ac11](https://github.com/Goloom-App/goloom/commit/8e0ac1123fc5982c93eb58d46c4401c25b7b86e8))
* **posts:** require an explicit title, centralized in CreatePostInput.Validate ([ce6bbe9](https://github.com/Goloom-App/goloom/commit/ce6bbe99f2788a796783edcaac1dec98bb9c9200))
* **provider:** add rate-limit aware retry with exponential backoff ([9649e56](https://github.com/Goloom-App/goloom/commit/9649e5629522adfcf7acb9d3bec1823c5535184c))
* **provider:** revoke OAuth token on the instance when disconnecting an account ([5dd8935](https://github.com/Goloom-App/goloom/commit/5dd8935c00efdbe22b3cfa148805c682325a40fe))
* **recurring:** add {main_counter} for announcement posts ([704f720](https://github.com/Goloom-App/goloom/commit/704f72098efddfb812181fc31b84a02204629c45))
* **recurring:** add announcement post templates ([f8e1d5c](https://github.com/Goloom-App/goloom/commit/f8e1d5c8ef927e401f1f8f46f0727a27b6cda65a))
* **recurring:** add edit flow, counter start, and AI controls ([28da0bf](https://github.com/Goloom-App/goloom/commit/28da0bf03e09dbda4fe643fc8d8d1dc405aa1395))
* **recurring:** add monthly_ordinal_weekday + template var expansion ([418e58e](https://github.com/Goloom-App/goloom/commit/418e58e7960353ea4dd9efa58081130f8568028f))
* **recurring:** add regenerate for occurrence and horizon ([084f607](https://github.com/Goloom-App/goloom/commit/084f6077c7464254f0a5cf4c955a66ffc7f58255))
* **recurring:** replace JSON textarea with visual recurrence form ([3f37c55](https://github.com/Goloom-App/goloom/commit/3f37c55ac7ccbd65f91612bc61e8000fc8725740))
* **recurring:** show human-readable schedule summary in template list ([da84307](https://github.com/Goloom-App/goloom/commit/da84307ed61f6bce35b7b868f379efc15afd83e6))
* **recurring:** support mixed ordinal weekday occurrence rows ([c0b670a](https://github.com/Goloom-App/goloom/commit/c0b670a07adf1bd4851575eb56538bda594f6d81))
* **recurring:** support multiple monthly ordinal weekdays ([4089ee9](https://github.com/Goloom-App/goloom/commit/4089ee95ff3196d44ac96951fcca11488f2371f9))
* **release:** version embedding + automated SemVer releases ([9b04fea](https://github.com/Goloom-App/goloom/commit/9b04fea5006686b1cce05f86a35e272c3ff88c17))
* **review:** show nav badge when review queue has items ([15dbd13](https://github.com/Goloom-App/goloom/commit/15dbd131f084fb037688bba0ac3cc9789171048f))
* **rss:** AI enhancement in Go scheduler, remove proactive RSS ([9154745](https://github.com/Goloom-App/goloom/commit/9154745c6228cd70d2a97f49f0e168cb51375cba))
* **store:** extend Store interface with AI method stubs ([1056d4b](https://github.com/Goloom-App/goloom/commit/1056d4ba8ec17721d8a210f2b6ace37fe32aa69a))
* **store:** implement AI entity CRUD for postgres and sqlite ([cb2ca83](https://github.com/Goloom-App/goloom/commit/cb2ca835d4cb901398e7b498732b06deb0b53bac))
* **ui:** 3-column composer layout, analytics sidebar nav, team settings cleanup ([2975ff9](https://github.com/Goloom-App/goloom/commit/2975ff911478c5fff8e380c0957d4a5170a714f4))
* **ui:** add AI agent configuration at user, team and admin level ([40f0dc6](https://github.com/Goloom-App/goloom/commit/40f0dc67f521bc30724956e35d9588dac266088b))
* **ui:** add AI chat and frontend refactoring plans, fix traefik compose and brand color support ([5c9d661](https://github.com/Goloom-App/goloom/commit/5c9d661d0bf9a87cd404de4a52623a7fd40349ed))
* **ui:** add AI service URL configuration to Team Settings ([155e5aa](https://github.com/Goloom-App/goloom/commit/155e5aa0f1529aaa082fa5ae8957a4a668c6b9d1))
* **ui:** add AI toggle, token management and profile analysis trigger to TeamProfileView ([cf69a89](https://github.com/Goloom-App/goloom/commit/cf69a89888ee040eee19f0b2255ebb175d8029ea))
* **ui:** add mobile post preview with modal overlay ([fcbe026](https://github.com/Goloom-App/goloom/commit/fcbe0266d7909e554f7d9152aab8ac60797cbe0c))
* **ui:** add swipe-to-dismiss gesture to mobile more-drawer ([1089e27](https://github.com/Goloom-App/goloom/commit/1089e272a4ff7309360b339b388d5048838ecabb))
* **ui:** business design refresh with collapsible sidebar, user menu and team brand color ([a60dcb0](https://github.com/Goloom-App/goloom/commit/a60dcb03705d632572ba274d7c6e3384c4fd7b4e))
* **ui:** complete mobile UI overhaul with swipe-to-delete and simplified cards ([bab004f](https://github.com/Goloom-App/goloom/commit/bab004f6f60d61a8c1a244577cabbdd0973d74ec))
* **ui:** complete PWA-first UI/UX redesign (2026) ([1be3b5a](https://github.com/Goloom-App/goloom/commit/1be3b5acbe3eff2f098d885241ff3287b39efd27))
* **ui:** direct preview on click, edit button in modal, and swipe-to-dismiss gesture ([be71a90](https://github.com/Goloom-App/goloom/commit/be71a9071cf1e9b37f07861767723fd57c2c562e))
* **ui:** move AI nav items into dedicated sidebar section ([437f7cc](https://github.com/Goloom-App/goloom/commit/437f7cc2ab569e841b622006aaf588d4dfa813c4))
* **ui:** open preview modal from dashboard upcoming posts ([17017e9](https://github.com/Goloom-App/goloom/commit/17017e9247fe9784e137d9a7880e2b9e886f9cc7))
* **ui:** proper sidebar styling, unified buttons, split AI Studio ([67969fe](https://github.com/Goloom-App/goloom/commit/67969fed4b545b76eb13258b0d68b384d4302089))
* **ui:** pull-to-refresh on mobile content views ([86d395e](https://github.com/Goloom-App/goloom/commit/86d395ef654df1b48e8a4ab34d099d7020bbd35b))
* **ui:** remove eye icon from calendar, horizontal dashboard cards, relative time ([cf5cbd6](https://github.com/Goloom-App/goloom/commit/cf5cbd68c8063df4adede99a9e972e23e8f5ddef))
* **ui:** share AI Studio primitives across views ([077a340](https://github.com/Goloom-App/goloom/commit/077a340302fedf552a5a5dddc5bbd17ca61c3268))
* **website:** rebuild marketing site with Bold-Dark design, Redoc API docs, MCP guide ([8fdf8ed](https://github.com/Goloom-App/goloom/commit/8fdf8ed419dd1c12491c8c9e3dee76cd6bfcdf8e))


### Bug Fixes

* add missing .avatar and .avatar__img styles to fix oversized profile images ([b0bc9af](https://github.com/Goloom-App/goloom/commit/b0bc9aff67b80e7f4da505f1c5986c52b6b7858c))
* Add missing icons to icons.tsx and fix build failure ([c92c330](https://github.com/Goloom-App/goloom/commit/c92c33075df97e8610477c167415b15568bca966))
* **agent:** never echo card text; lead-in before card tools ([23a7976](https://github.com/Goloom-App/goloom/commit/23a797646a2aa9fd7e059ecdb5d3d49ae5a258b8))
* **agent:** stop composer revise loop; fetch GitHub READMEs ([0876b1a](https://github.com/Goloom-App/goloom/commit/0876b1ad401511eb8761d6dc94e325f5bc9374c4))
* **ai-service:** align Docker COPY path with Python 3.14 image ([ae22997](https://github.com/Goloom-App/goloom/commit/ae22997f9c7136641cc3277a54d9afaa8f89c88c))
* **ai-service:** coerce invalid account_content_override from LLM ([5c81210](https://github.com/Goloom-App/goloom/commit/5c812105436e723b5817cada1e14498a6284abcc))
* **ai-service:** fit AI optimize output to account char limits ([30e4d9b](https://github.com/Goloom-App/goloom/commit/30e4d9b83538f9b39931910b6fc04dc582cff2e4))
* **ai-service:** resolve job dispatch, JSON parsing, and config bugs ([8bc7a78](https://github.com/Goloom-App/goloom/commit/8bc7a7878f86989024e9065c4310df7e12bd6c93))
* **ai-service:** use 'python -m uvicorn' in Dockerfile CMD ([11263c7](https://github.com/Goloom-App/goloom/commit/11263c7f8eca82c6252c727a091ffc4b54b4f09b))
* **ai:** adaptive per-model token budget on truncation ([#78](https://github.com/Goloom-App/goloom/issues/78)) ([f6c0ad3](https://github.com/Goloom-App/goloom/commit/f6c0ad3f809b55e412ec9b48299bdbe3b2c35efb))
* **ai:** add publication plan for recurring announcement vs event ([85eb0a9](https://github.com/Goloom-App/goloom/commit/85eb0a933882ca89d0b4c4a5be4a35ec2f82f037))
* **ai:** distinguish recurring announcement vs main event dates ([9609e48](https://github.com/Goloom-App/goloom/commit/9609e482f089f949ab7f51ec0ec35696fb1f27d3))
* **ai:** don't write the scheduled posting time into recurring posts ([#79](https://github.com/Goloom-App/goloom/issues/79)) ([03a59a3](https://github.com/Goloom-App/goloom/commit/03a59a3680252ac25a664ee283ad68a1099fcd60))
* **ai:** drop unsupported temperature for newer OpenAI models ([1f1c95a](https://github.com/Goloom-App/goloom/commit/1f1c95aa4322d1d50cdffaaf0c474fc4558c8642))
* **ai:** enforce JSON output and stop failing on truncation ([f7778aa](https://github.com/Goloom-App/goloom/commit/f7778aae2021814aa33268a3393a47c0597f0a43))
* **ai:** flatten prompt sections for clearer hierarchy ([3228ecb](https://github.com/Goloom-App/goloom/commit/3228ecbf6ee1099cc059855ea9b39aa81ef0b74f))
* **ai:** generic recurring grounding with editorial flexibility ([507288a](https://github.com/Goloom-App/goloom/commit/507288aae99c320b2c80ea441f8cdd543bcf7dc6))
* **ai:** generic RSS prompts, hashtags in post text ([86e5659](https://github.com/Goloom-App/goloom/commit/86e56599e8725d263542ac46c6279686012da934))
* **ai:** ground episode posts in RSS show notes ([76d94ac](https://github.com/Goloom-App/goloom/commit/76d94acab921a69a2235a48e36eda1dba302b73d))
* **ai:** maximize primary post length for multi-account generation ([4cb277f](https://github.com/Goloom-App/goloom/commit/4cb277f7434887c016b59d38b903a634a0be0947))
* **ai:** recurring jobs no longer fail on missing title ([6a778f1](https://github.com/Goloom-App/goloom/commit/6a778f169a94451fac470208a35884e49324738c))
* **ai:** reinforce brand voice in task prompt and preview UI ([b1d6197](https://github.com/Goloom-App/goloom/commit/b1d61979e544f013adc3cacda699df74d43debe6))
* **ai:** rewrite recurring posts for variation not template polish ([24f09c8](https://github.com/Goloom-App/goloom/commit/24f09c8a13f0605cd43e02fe5720aa5cbfa9b712))
* **ai:** stop recurring posts inventing episode topics ([60ecf76](https://github.com/Goloom-App/goloom/commit/60ecf7641b488fb898be7c92da4e15a80f0e1bd9))
* **ai:** stop recurring regenerate falling back to template ([2b1daf2](https://github.com/Goloom-App/goloom/commit/2b1daf24c729a683604ff0fb15a59a10b954deeb))
* **ai:** use embedded context from job payload, prevent silent callback failures ([143b0f7](https://github.com/Goloom-App/goloom/commit/143b0f74ec9beb8aa1f31cdfbb5315aa6a96a555))
* **ai:** use rendered recurring template as timing source ([68a9060](https://github.com/Goloom-App/goloom/commit/68a906023290787340e4e316ea8bb914c63d6582))
* **analytics:** fill chart series through today ([41da281](https://github.com/Goloom-App/goloom/commit/41da28109f9d45723d3c9d95e870ae7cbfafb5b0))
* **analytics:** filterable heatmap, account cards as filter, stop hashtag flicker ([79e65dd](https://github.com/Goloom-App/goloom/commit/79e65dd79441ff798fc827606ad1ac238e9f4cad))
* **analytics:** rename misleading reach metric to network size (issue [#16](https://github.com/Goloom-App/goloom/issues/16)) ([5ef72dd](https://github.com/Goloom-App/goloom/commit/5ef72dd04c12e1e602581c541b721a4218773618))
* **analytics:** restore post metrics in preview and analytics posts tab ([c866b37](https://github.com/Goloom-App/goloom/commit/c866b37aec114d5d84b34daf175fb52dc69faa3f))
* **analytics:** sync post metrics sooner and expand inline ([a00e48d](https://github.com/Goloom-App/goloom/commit/a00e48d25fa115b45ce611f50ffabc3ff4c87197))
* **analytics:** year in post dates, stop metrics flicker, link to platform ([6515375](https://github.com/Goloom-App/goloom/commit/6515375e1547d3dd9c00e9983f963539f94c566c))
* **api:** add profile_analysis to isValidAIJobType ([0fe6fd6](https://github.com/Goloom-App/goloom/commit/0fe6fd6692f49e3afcbcfeb755b663e585fecdac))
* **api:** decode PATCH post JSON with snake_case field tags ([c3b78fd](https://github.com/Goloom-App/goloom/commit/c3b78fd0fda6bc44ab875be436d0ea4a4e763414))
* **auth:** return 500 (not 401) when session lookup fails on a backend error ([25b3023](https://github.com/Goloom-App/goloom/commit/25b302301801fc88d90aa99a7efb3f5e2d23606e))
* **bluesky:** parse getPosts postView for engagement metrics ([65fa57c](https://github.com/Goloom-App/goloom/commit/65fa57c52cf5b6414830e23c514224f7846d04c8))
* **calendar:** add delete button to desktop live preview ([c853bd1](https://github.com/Goloom-App/goloom/commit/c853bd1fb782a806fb6033c4fcfafe381a654826))
* **ci:** build image on go 1.26.4 to satisfy go.mod toolchain ([019e4a0](https://github.com/Goloom-App/goloom/commit/019e4a03b6baed4550b1da7de7f906b5b247c3a3))
* **ci:** pin pnpm version and avoid corepack registry lookup ([3378dc1](https://github.com/Goloom-App/goloom/commit/3378dc1981c6459a4616dae9dce74f3fb94b4a9c))
* **composer:** make mobile create post usable ([3000779](https://github.com/Goloom-App/goloom/commit/30007794a6f14d4f87d9acb917e9b3bc83b71a28))
* **composer:** open fullscreen view and restore prior section ([b8c06ce](https://github.com/Goloom-App/goloom/commit/b8c06cebe54ed4c98641c96a0fe49357f2dc2704))
* **composer:** per-account limit checks respect content overrides ([2117a5a](https://github.com/Goloom-App/goloom/commit/2117a5af6ebf5ad84741864c03ca440545107987))
* **dashboard:** Network Trend shows the day's growth again, not network size ([3142075](https://github.com/Goloom-App/goloom/commit/3142075d6e7314886793a0563ef5600f84a2d215))
* **dashboard:** show daily deltas in performance sparklines ([de4e58d](https://github.com/Goloom-App/goloom/commit/de4e58daad59d4f842c958baca13ab153d2cf348))
* **dashboard:** stop graph flicker and show real network growth ([#100](https://github.com/Goloom-App/goloom/issues/100), [#101](https://github.com/Goloom-App/goloom/issues/101)) ([079b59d](https://github.com/Goloom-App/goloom/commit/079b59da01d7c956bb53c592e391ad3808c63257))
* **dashboard:** use cumulative metrics in performance sparklines ([4ffea8b](https://github.com/Goloom-App/goloom/commit/4ffea8b8b46bde9471e6f57d6d7576ede6aac0a0))
* **db:** migrate post_templates announcement columns on existing DBs ([d8704e9](https://github.com/Goloom-App/goloom/commit/d8704e91a905f3ca7b9af71a4f6e63c4a113a3e4))
* **deps:** add missing runtime dependencies ([f963167](https://github.com/Goloom-App/goloom/commit/f9631679ef01acd18c8554429f88c2e70d187a82))
* **deps:** pin typescript-eslint to 8.60.1 for supply-chain policy ([79d38d9](https://github.com/Goloom-App/goloom/commit/79d38d9db36a758cf9b40a55c002805d96fc396f))
* **deps:** update dependency lucide-react to ^1.16.0 ([4d3293f](https://github.com/Goloom-App/goloom/commit/4d3293f7ffbd9bd75c27a8bb1ec1a1cbf2a1d645))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.19.0 ([a2ada0a](https://github.com/Goloom-App/goloom/commit/a2ada0ae1a0accc81be55ecbd5962c8f898cbd57))
* **deps:** update module github.com/jackc/pgx/v5 to v5.10.0 ([95f1746](https://github.com/Goloom-App/goloom/commit/95f17465e1c35882e5861d100b9fc3f67d72b81e))
* **deps:** update module github.com/puerkitobio/goquery to v1.12.0 ([a35775c](https://github.com/Goloom-App/goloom/commit/a35775c34a60f89e5b151c06cbff0715f9469b43))
* **deps:** update module modernc.org/sqlite to v1.50.1 ([31d525c](https://github.com/Goloom-App/goloom/commit/31d525cf63a287d6d67d7f8dba03670f0f8f82bd))
* **deps:** update module modernc.org/sqlite to v1.52.0 ([16a94d7](https://github.com/Goloom-App/goloom/commit/16a94d7a5d4bb18d2c7d3f3874e9790921a452e4))
* **deps:** update module modernc.org/sqlite to v1.53.0 ([#2](https://github.com/Goloom-App/goloom/issues/2)) ([eb791ce](https://github.com/Goloom-App/goloom/commit/eb791cef1e93924dcfd3e7ac1104ab4d60acdf02))
* **deps:** update tanstack-query monorepo to ^5.100.10 ([7277f71](https://github.com/Goloom-App/goloom/commit/7277f71d8075e2412115e545b94f20da5562dbef))
* dispatch to /api/v1/jobs, fix profile analysis write-back, add job visibility ([7d93b7a](https://github.com/Goloom-App/goloom/commit/7d93b7ac5674b71065b827aea2e5bef8f75829d8))
* **docker:** align pnpm version with packageManager field ([2aa61b4](https://github.com/Goloom-App/goloom/commit/2aa61b4e437e3c48969c74ced0b263da9de2d6c6))
* **docker:** copy locale catalogs into frontend build stage ([2d0b144](https://github.com/Goloom-App/goloom/commit/2d0b1442335554f84a20136aa31d467a42d493ed))
* **docker:** embed locale catalogs in frontend build stage ([a44d28b](https://github.com/Goloom-App/goloom/commit/a44d28bb1f404dc2d928482a18a09ceed1df330a))
* **docker:** fail fast when locale JSON missing in build context ([d28816e](https://github.com/Goloom-App/goloom/commit/d28816ebd5c3ba8d0f606857ab8d2ae3006de58e))
* **docker:** harden frontend-builder for Dockhand ([0634778](https://github.com/Goloom-App/goloom/commit/063477805df2123286fa1cc59029158c6702221d))
* **docker:** purge stale ProactiveTriggersView before frontend build ([964b4af](https://github.com/Goloom-App/goloom/commit/964b4af91584debab414751d459ccaf1df6ffe7a))
* **docker:** restore single-stage frontend build for Dockhand ([03ff00d](https://github.com/Goloom-App/goloom/commit/03ff00dd509cd2c209d36e220d715ec2ec1a85e5))
* e2e test locators + form accessibility ([b91e347](https://github.com/Goloom-App/goloom/commit/b91e347ec36b8fa8ed4da4a49ec2c531a92587fc))
* **e2e:** add level:1 to heading locator to avoid strict-mode violation ([de09d55](https://github.com/Goloom-App/goloom/commit/de09d556e4399238f3957b1d97ec7fee3016a654))
* **e2e:** align AI specs with redesigned generate and campaign UI ([6b39ba2](https://github.com/Goloom-App/goloom/commit/6b39ba2c63cd90e1266ed9b96a1c664e45469253))
* **e2e:** stabilize review queue nav after badge ([3f5414d](https://github.com/Goloom-App/goloom/commit/3f5414d2623f90db81b3016f58818c908c7c33ff))
* **e2e:** target composer message field, not content scope tablist ([f8a6438](https://github.com/Goloom-App/goloom/commit/f8a6438bd962c80e174968defd320464bf1791a8))
* **e2e:** target recurring add-template button by test id ([d878592](https://github.com/Goloom-App/goloom/commit/d8785924d0e6d8c2f8e45c8703e397827fbad204))
* ensure PostComposer uses sidebar preview on desktop and suppress modal logic ([e63aeea](https://github.com/Goloom-App/goloom/commit/e63aeea1ba36661f461e6c384cd3047ae1a1b6d6))
* **frontend:** clear eslint errors blocking the CI lint gate ([ffba1e6](https://github.com/Goloom-App/goloom/commit/ffba1e6fc152ad582255fc14689d594475a83fdf))
* **frontend:** map ai-trigger job_id for composer optimize ([d1e3be1](https://github.com/Goloom-App/goloom/commit/d1e3be12e0142c8bfa4600b4a0343ab469c1adde))
* **frontend:** open post preview in sidebar on desktop ([6371e29](https://github.com/Goloom-App/goloom/commit/6371e29886f0b9d24ace3d51c1d20c9117aa5340))
* **frontend:** post card badges and recurring template modal ([5a3455e](https://github.com/Goloom-App/goloom/commit/5a3455e551745775dcf00485a8705ecf4cb9cb02))
* **frontend:** remove locales symlink breaking Dockhand deploy ([84ee80f](https://github.com/Goloom-App/goloom/commit/84ee80f3f2e0b51129b9c89e89ab7831de2888c0))
* **frontend:** sync pnpm lockfile for typescript-eslint 8.60.1 ([95217c5](https://github.com/Goloom-App/goloom/commit/95217c54b910a24a7d1d553fc09163bf9de88afe))
* go tests + playwright test + CI cache proposal ([333e04d](https://github.com/Goloom-App/goloom/commit/333e04d87c0cdf73873e41617755a6cae5a27b9c))
* harden ResolvePostStatusOnUpdate to prevent accidental immediate posting of future-dated updates ([eaa4abe](https://github.com/Goloom-App/goloom/commit/eaa4abefaef8e98dbfc634e75d370950682f4430))
* implement ListAllPostVersionsForTeam in postgres and mockStore for build/test parity ([70ff219](https://github.com/Goloom-App/goloom/commit/70ff2199c645874678c2eb4e1434b1cc9066c91d))
* **import:** dedupe goloom posts by mastodon id and uri ([231424e](https://github.com/Goloom-App/goloom/commit/231424ec6a3da808be1f7827151324488c17ba43))
* **import:** paginate old posts import and add loading spinner ([2d8507b](https://github.com/Goloom-App/goloom/commit/2d8507b230e3e5a4a55d1651cf1d61c92f09f1f6))
* **mcp:** every tool call failed unauthorized; owners were locked out ([e809d5b](https://github.com/Goloom-App/goloom/commit/e809d5b6f559d8b7ce2af6680588a9b9d32efd69))
* **mcp:** run Streamable HTTP stateless so follow-up calls don't fail handshake ([82cf40c](https://github.com/Goloom-App/goloom/commit/82cf40c4e450cc8eb55b3e1a21476bb9b6f0c23e))
* **mcp:** switch to Streamable HTTP transport, fix AddTool panic causing 502 ([83d131f](https://github.com/Goloom-App/goloom/commit/83d131f80296a8da049a86dd6a0857eaf4d5406d))
* **mcp:** validate post tools — char limits, cross-team targets, overrides ([2b76f0b](https://github.com/Goloom-App/goloom/commit/2b76f0b58efe41cbea5cf1037822145994461ddb))
* **metrics:** record imported post metrics on post date, not import date ([f52988b](https://github.com/Goloom-App/goloom/commit/f52988b3b1788f6c6559c926dacf7de16d5dfb07))
* mobile responsiveness for analytics view and accounts tab ([830d65f](https://github.com/Goloom-App/goloom/commit/830d65f747f23380ca181956400fc263fe23a0e8))
* **post:** ensure future posts are not marked as posted via API ([b25e4ad](https://github.com/Goloom-App/goloom/commit/b25e4adcb04282ad01ea85a18475c7faab334b46))
* **postgres:** stop narrowing scheduled_posts source on startup ([a5b0b90](https://github.com/Goloom-App/goloom/commit/a5b0b9047bd451eaffed487a1484de654be71b14))
* **posts:** require a team for mutations, persist resolved team (review) ([9500f31](https://github.com/Goloom-App/goloom/commit/9500f31a8b314eea19dbc37638883f8e44866b68))
* **posts:** scope stale versions on target-shrink; validate AI-draft targets (review) ([577b0c1](https://github.com/Goloom-App/goloom/commit/577b0c18d03c6fc4706da7ce79fdc98f89e370b8))
* **proactive:** honor cron schedule and RSS first-check modes ([3e23043](https://github.com/Goloom-App/goloom/commit/3e23043b43bfbbe724cf7f5304beba412f3cd7fa))
* **recurring:** clarify announcement UX and allow converting back ([9a24bb4](https://github.com/Goloom-App/goloom/commit/9a24bb4ae8526830f0d83b2cb866bdfde95860fa))
* **recurring:** stop announcement migration from deleting orphan templates. ([3491106](https://github.com/Goloom-App/goloom/commit/3491106080b5d1ccceb1155caabd7b977ac5ce21))
* refactor composer logic to use section-based routing on desktop and modal on mobile (close [#24](https://github.com/Goloom-App/goloom/issues/24)) ([4e992f0](https://github.com/Goloom-App/goloom/commit/4e992f0a993afb133fc3ab9764d4909346c5f96d))
* remove HTML sanitization from post content and link avatars in archive ([4ca863a](https://github.com/Goloom-App/goloom/commit/4ca863a56cd1ed24a8ef16ded4a94095421285c6))
* resolve reported AI generation and preview UI bugs ([fe944ee](https://github.com/Goloom-App/goloom/commit/fe944eefa86f9239affc34857f623c2af5dd626c)), closes [#70](https://github.com/Goloom-App/goloom/issues/70) [#67](https://github.com/Goloom-App/goloom/issues/67) [#66](https://github.com/Goloom-App/goloom/issues/66) [#65](https://github.com/Goloom-App/goloom/issues/65) [#27](https://github.com/Goloom-App/goloom/issues/27)
* resolve syntax error in http.go after refactoring ([2086aeb](https://github.com/Goloom-App/goloom/commit/2086aeb3a9f0b22eb5fb996ec15df0fcfec6a6a4))
* **rss:** repair Postgres active feed query for scheduler ([9cc28e3](https://github.com/Goloom-App/goloom/commit/9cc28e36ea4b104bdc8034dfcb043328b2378989))
* **scheduler:** add missing log stub methods to mockStore ([ae55b5b](https://github.com/Goloom-App/goloom/commit/ae55b5ba5e8d4e8459b6d70e11640d44b5dbaefa))
* **scheduler:** declare expandedTitle before AI enhancement path ([2d94c0c](https://github.com/Goloom-App/goloom/commit/2d94c0c36515795d71c62c462f23ef7947202b44))
* **scheduler:** implement job locking to prevent race conditions in distributed setups (issue [#23](https://github.com/Goloom-App/goloom/issues/23)) ([8f0305a](https://github.com/Goloom-App/goloom/commit/8f0305ae52555ef13cc372746bfeff0e153b636e))
* **scheduler:** keep {counter} placeholders until publish time ([37c3eea](https://github.com/Goloom-App/goloom/commit/37c3eea202bf232810a6a30725327e5751b3f90b))
* **security:** bump Go toolchain to 1.26.4 on main ([7427173](https://github.com/Goloom-App/goloom/commit/7427173a8ec5ae8cc97a362d35c3928c232b841e))
* **settings:** clean up expired web sessions in API token list ([4056130](https://github.com/Goloom-App/goloom/commit/4056130392a3236d9db8dd6a9f09e9496a7fe590))
* **store:** add missing audit_events table to the postgres runtime schema ([bd6e234](https://github.com/Goloom-App/goloom/commit/bd6e2342f572d43f03b858d78322d3ec9490c18c))
* **store:** add missing template columns in GetScheduledPostByID, add regression test ([2fd22b5](https://github.com/Goloom-App/goloom/commit/2fd22b5f4f86697d9afff9a3bcede7fa94fa0070))
* **store:** detect web session tokens as OIDC kind to bypass scope checks ([fc89d61](https://github.com/Goloom-App/goloom/commit/fc89d61baf6f56e5e9128eb00cba0bef5f452303))
* **store:** postgres schema breaks on fresh databases ([38f1310](https://github.com/Goloom-App/goloom/commit/38f13100d3faaa8d2fdf1e33252b7743d6617f3e))
* **teams:** enable external post monitor on personal workspace ([3a03a47](https://github.com/Goloom-App/goloom/commit/3a03a47f126b5136c1d29e9b9605ae521dc68603))
* **ui:** add confirmation dialogs for destructive admin/settings actions (issue [#22](https://github.com/Goloom-App/goloom/issues/22)) ([ff0bfe8](https://github.com/Goloom-App/goloom/commit/ff0bfe84ea9fe0e5b26ccba4f7011868e22f3dea))
* **ui:** enable post editing on mobile calendar list view ([7a08731](https://github.com/Goloom-App/goloom/commit/7a0873167fa3338a5d3ebe3c9c9b754dc1b207cf))
* **ui:** fix header icons, card width, and toggle placement ([438c8c1](https://github.com/Goloom-App/goloom/commit/438c8c1bec1103558ca0a6420f269c3755eb9c98))
* **ui:** improve recurring template cards layout and readability ([8666452](https://github.com/Goloom-App/goloom/commit/866645222b76a1de7c50e7a33fe71ff1d3fb2519))
* **ui:** improve UI/UX consistency across views ([e381479](https://github.com/Goloom-App/goloom/commit/e3814793891daf2301fb33a818d317bbed05be8f))
* **ui:** inline icons in headers, use stack layout for lists ([75b95ee](https://github.com/Goloom-App/goloom/commit/75b95ee2f9e808e768d52368eaa519f23206c607))
* **ui:** make workspace menus readable and add installable app icons ([a8205d4](https://github.com/Goloom-App/goloom/commit/a8205d44c2eae2e924cf54ceb9a31e1039929685))
* **ui:** mobile nav order Home-Calendar-Post-Media-More, drawer item backgrounds ([3c515ca](https://github.com/Goloom-App/goloom/commit/3c515caf1f388c5b523a2955d30c7c5d0b670e38))
* **ui:** move AI toggle and token management back to Team Settings ([9014a05](https://github.com/Goloom-App/goloom/commit/9014a05997939bd3b627942bcb1f99cc58e87443))
* **ui:** resolve all ESLint and type issues ([1c327a7](https://github.com/Goloom-App/goloom/commit/1c327a7ab0d7ff457e1e16061b125241262b9c31))
* **ui:** resolve build errors after redesign ([ab5a326](https://github.com/Goloom-App/goloom/commit/ab5a326067ed94087588fd98accfa73e08329f08))
* **ui:** resolve transparent dropdown/drawer backgrounds, refactor composer to 3-column layout ([b3dbbd3](https://github.com/Goloom-App/goloom/commit/b3dbbd3bfbbf6929fd9fa10d009410f04f4d3e6a))
* **ui:** restore frontend build by wiring composer preview prop ([a0b2240](https://github.com/Goloom-App/goloom/commit/a0b22407f345611c3d92b9ad08e88a2c72d289ff))
* **ui:** restructure Automation header with SectionCard and Zap icon ([0a71729](https://github.com/Goloom-App/goloom/commit/0a71729cfbc5a54f6cb48299a678e665fd9ec9df))
* **ui:** show post overrides in previews and refresh data periodically ([465d287](https://github.com/Goloom-App/goloom/commit/465d2876aac91f9665caaa99ecdec83dc464841a))
* **ui:** unify RSS Feed and Recurring template card design ([a648d7a](https://github.com/Goloom-App/goloom/commit/a648d7afeb741cb370abc87c1118c2e3e70cfaed))
* **ui:** use correct dialog CSS classes for ImportOldPostsDialog ([0bc0e45](https://github.com/Goloom-App/goloom/commit/0bc0e458d4ba3068df2c1daaf581b3d369aa3ff4))
* **website:** upgrade to Astro 6 and Starlight 0.40 (combined) ([#73](https://github.com/Goloom-App/goloom/issues/73)) ([4ec3d8b](https://github.com/Goloom-App/goloom/commit/4ec3d8bfbe3227b7d5df05bf80f71c1e5c6b6a2e))


### Performance Improvements

* **store:** add legacy migration for idx_post_targets_metrics_sync ([584d0cc](https://github.com/Goloom-App/goloom/commit/584d0ccf245f72cfc07a9e6ecf27c96ac28fbc65))
