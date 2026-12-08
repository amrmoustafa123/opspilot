# Changelog

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.6.3] - 2026-12-08

### 🐛 Bug Fixes

- fix(ci): checkout repository before creating PR ([`8044ca0`](https://github.com/amrmoustafa123/opspilot/commit/8044ca0dd41006cd2b66084d5e8173bd51b76c00))
- fix(ci): fetch full history for PR creation ([`7bf9c67`](https://github.com/amrmoustafa123/opspilot/commit/7bf9c6780d3834924d8a0956ac8118b43b93c666))
- fix(ci): robust PR existence check ([`26247db`](https://github.com/amrmoustafa123/opspilot/commit/26247db271c5be7b9b8b70c56169614f2907ebf2))
- fix: Changed to golang:1.23 (latest stable), Fixed indentation so .service-node.empty and .service-node are properly nested inside @media (min-width:761px), Restored .strip() to prevent duplicate release notes entries from inconsistent whitespace ([`bfb9afe`](https://github.com/amrmoustafa123/opspilot/commit/bfb9afec28790f99b68e26db8027894d71a0dd46))

### 🛠️ Maintenance & Refactoring

- chore(ci): restore auto-pr workflow and mergecheck config ([`1a2329a`](https://github.com/amrmoustafa123/opspilot/commit/1a2329a0cc5a6e07c47e56f0780804a31c104fdc))
- chore: remove auto-pr workflow ([`78781de`](https://github.com/amrmoustafa123/opspilot/commit/78781de2760d5dfdebab1d13d906b2bbe7ea7ada))
- refactor(ci): group identical commit subjects in release notes ([`bc82a8a`](https://github.com/amrmoustafa123/opspilot/commit/bc82a8a5787fc83101b0b846d386588b71d072e8))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.6.2] - 2026-12-08

### 🛠️ Maintenance & Refactoring

- chore: create codeql.yml ([`319bdc8`](https://github.com/amrmoustafa123/opspilot/commit/319bdc8f48c4e604109f9f3c939147b87139d0dd))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.6.1] - 2026-12-08

### 🛠️ Maintenance & Refactoring

- chore: create scorecard-analysis.yml ([`a3bfccf`](https://github.com/amrmoustafa123/opspilot/commit/a3bfccf9260181ac6a85696beb3c971b0f4f5d4a))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.6.0] - 2026-12-08

### 🚀 Features

- feat: Update README.md to add more badges ([`dd040df`](https://github.com/amrmoustafa123/opspilot/commit/dd040df5660d0c64cac4dc989b50cee8dba2f8be))

### 🛠️ Maintenance & Refactoring

- chore: Update README.md ([`e8c6094`](https://github.com/amrmoustafa123/opspilot/commit/e8c6094e8f5e668a4033d1a05c567a7bac56e8d2))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.5.1] - 2026-12-05

### 🐛 Bug Fixes

- fix(ci): update runner label from ubuntu-latest-deploy to ubuntu-latest ([`045d8e7`](https://github.com/amrmoustafa123/opspilot/commit/045d8e7a670d5c9c9854ff4f2d727e67162dca83))

### 🛠️ Maintenance & Refactoring

- test(k8s): add unit tests for standalone fallback client ([`cb2d3aa`](https://github.com/amrmoustafa123/opspilot/commit/cb2d3aae79bd874d229ab3b490c2dd44ddae8567))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.5.0] - 2026-12-04

### 🚀 Features

- feat(ui): update system design to display 4x4 component grid ([`b311e9d`](https://github.com/amrmoustafa123/opspilot/commit/b311e9d6fc344bcb9363d9d6bf7803595691b379))

### 🐛 Bug Fixes

- fix(deploy): validate deployer RBAC before rollout ([`765e4dc`](https://github.com/amrmoustafa123/opspilot/commit/765e4dc9f329a53b1a2e4afcace699d73e921551))
- fix(ui): calculate architecture link bounds ([`d1adc23`](https://github.com/amrmoustafa123/opspilot/commit/d1adc23397cb124b310325195105b244499566db))
- fix(docker): verify Compose store recovery ([`9f9aeed`](https://github.com/amrmoustafa123/opspilot/commit/9f9aeedff12b832d7e2b92a659dc9e919ed0e76a))
- fix(ai): handle Gemini 429/503 and add recovery demos ([`77dba71`](https://github.com/amrmoustafa123/opspilot/commit/77dba71c9675794cb791e66ea7174932659edb7d))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.7] - 2026-12-03

### 🛠️ Maintenance & Refactoring

- chore(deps): bump k8s.io/client-go from 0.37.2 to 0.37.3 ([`f210ea7`](https://github.com/amrmoustafa123/opspilot/commit/f210ea72cd7940bd8e8e4a2019eabc7e54dee1f9))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.6] - 2026-12-03

### 🛠️ Maintenance & Refactoring

- chore(deps): bump actions/checkout from 4 to 7 ([`949ac70`](https://github.com/amrmoustafa123/opspilot/commit/949ac7000f492d73ae90ad2c43ab56a47ee602ab))
- chore(deps): bump actions/setup-python from 5 to 7 ([`15fbb41`](https://github.com/amrmoustafa123/opspilot/commit/15fbb4128e36ead6581939c17fd5dc077a8bd4ae))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.5] - 2026-12-03

### 🐛 Bug Fixes

- fix(deploy): allow scoped rollout status watches ([`8df596b`](https://github.com/amrmoustafa123/opspilot/commit/8df596bdfa58fb75dddd43d4b95da8bd9d20c1d0))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.4] - 2026-12-03

### 🛠️ Maintenance & Refactoring

- ci(deploy): auto-deploy owner-triggered runs ([`b129128`](https://github.com/amrmoustafa123/opspilot/commit/b129128173a279a81b0f4f2553cb2a2dff556f40))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.3] - 2026-12-02

### 🛠️ Maintenance & Refactoring

- ci(deploy): gate k3s rollout behind environment approval ([`9f2e70b`](https://github.com/amrmoustafa123/opspilot/commit/9f2e70b22c25f5e92d489813546c79c5287fd90c))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.2] - 2026-12-02

### 🛠️ Maintenance & Refactoring

- ci: enable manual main deployment ([`64646e6`](https://github.com/amrmoustafa123/opspilot/commit/64646e6846f34e4379c4ca4bbaf3c63ad5881367))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.4.0] - 2026-12-02

### 🚀 Features

- feat(k8s): add standalone fallback mode and persistent compose setup ([`063da6c`](https://github.com/amrmoustafa123/opspilot/commit/063da6cc4d4b3dcf7a04814b37822fe36115f580))
- feat: add Google Tag Manager tracking to OpsPilot and demo store - Added GTM script to opspilot control panel (cmd/server/web/index.html) - Added GTM script to demo store (demo-projects/fieldworks-store/cmd/demo-store/web/index.html) - GTM ID: GTM-5FG37L3L ([`76e61cd`](https://github.com/amrmoustafa123/opspilot/commit/76e61cd65b96585c8a5f9ffdca0657a5b30fe2af))
- feat(ui): add plausible analytics ([`52cf558`](https://github.com/amrmoustafa123/opspilot/commit/52cf5589225ec40a2604a46dcb255b00e2ee1bab))
- feat(ui): update system design to display 4x4 component grid ([`c663ade`](https://github.com/amrmoustafa123/opspilot/commit/c663adecdf02c15952c261c0504f5b28ce43ab3e))

### 🐛 Bug Fixes

- fix(ui): improve store zoom layout and inject git build metadata ([`7a552a2`](https://github.com/amrmoustafa123/opspilot/commit/7a552a2c9f48c74d1de7aeabda11e6b8a4f77214))
- fix(ui): run demo-store sidecar and clean up system design grid ([`5430b87`](https://github.com/amrmoustafa123/opspilot/commit/5430b874af22b31f2f5e4fdf447de034e50c253d))
- fix(readme): Remove GitHub Version badge from README ([`edd1e87`](https://github.com/amrmoustafa123/opspilot/commit/edd1e879c7da50b3199fbe89732218df4cde3db5))
- fix(ui): fix architecture diagram SVG rendering - Fixed updateArchitectureLinks() calculating store box dimensions - Changed hardcoded width:0/height:0 to Math.max(1, right-left) and Math.max(1, bottom-top) - Prevents SVG path curves from breaking when store pods evict or change ([`a606139`](https://github.com/amrmoustafa123/opspilot/commit/a6061398719fd8e8226bb6bd6ea60142c18dbb84))
- fix(ui): prevent service node flickering on missing pod list ([`01b6c74`](https://github.com/amrmoustafa123/opspilot/commit/01b6c74c0d0a66a85b8065ff71ed7d19aeeda7c3))
- fix(ui): prevent cart button link wrap on mobile ([`538f5f6`](https://github.com/amrmoustafa123/opspilot/commit/538f5f6c948a9f92a20d284969ca7fd70b345c3e))
- fix: fix mermaid diagram syntax for node labels with parentheses ([`5a5c87b`](https://github.com/amrmoustafa123/opspilot/commit/5a5c87b03a27c9408ea515358026c5b6572d6d94))

### 🛠️ Maintenance & Refactoring

- ci: switch workflows to ubuntu-latest runners ([`1e06f23`](https://github.com/amrmoustafa123/opspilot/commit/1e06f23c0dfe41b8139b494063b95fc775f21b7f))
- docs: add OpsPilot logo and product tagline to README ([`1dfa9d7`](https://github.com/amrmoustafa123/opspilot/commit/1dfa9d7229d68f4d28fa864847c4cc80b9d3834d))
- chore: update GitHub repository links to amrmoustafa123/opspilot ([`6076a51`](https://github.com/amrmoustafa123/opspilot/commit/6076a519ef07c944842b065cbb9cf344055e340e))
- chore: update runs-on field for workflows to the custom runner ([`2809f34`](https://github.com/amrmoustafa123/opspilot/commit/2809f3470dee037bc76e8b8b5572be2094435ba1))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.3.3] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- docs: combine Why I Built It paragraphs into single concise section and remove duplicate ([`5dcfd70`](https://github.com/oceansync/opspilot/commit/5dcfd70b6c37ba0b0c2d7613ef3cea88171e0c2e))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.3.2] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- chore: update dependabot config for conventional commits format ([`c83f7fc`](https://github.com/oceansync/opspilot/commit/c83f7fcdc355c66eb75007b87ba846fedf6b06ed))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.3.1] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- docs: reword README with personal narrative about why built, problem solved, and benefits gained ([`7b0e6c6`](https://github.com/oceansync/opspilot/commit/7b0e6c6721fd016c9546b8ea36257fc4578e44cb))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.3.0] - 2026-11-29

### 🚀 Features

- feat: make system design block grid responsive for desktop and mobile ([`a7f798e`](https://github.com/oceansync/opspilot/commit/a7f798ec38a05fbcc774a0d044c407c34afc4f58))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.2.2] - 2026-11-29

### 🐛 Bug Fixes

- fix(web): correct CSS property style.color instead of style.textColor ([`b80b0cf`](https://github.com/oceansync/opspilot/commit/b80b0cfa6e163d6124c64536af1b1424bc7590b4))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.2.1] - 2026-11-29

### 🐛 Bug Fixes

- fix(web): add pod health status color coding (green/amber) ([`722ddaa`](https://github.com/oceansync/opspilot/commit/722ddaa3d95fbffc282ce38283aded40448e3ea6))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.2.0] - 2026-11-29

### 🚀 Features

- feat(k8s): add opspilot.amr.csproject.org Ingress with TLS ([`0303179`](https://github.com/oceansync/opspilot/commit/030317914bbb12c2ddc56301847ed3cea365f894))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.5] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- docs(readme): replace hardcoded version with dynamic GitHub version badge ([`954ce48`](https://github.com/oceansync/opspilot/commit/954ce48980486f91d99a44e6a30bc9343834a9b1))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.0] - 2026-11-29

### 🚀 Features

- feat(ci): add dependabot configuration for gomod and github-actions ([`7081a48`](https://github.com/oceansync/opspilot/commit/7081a48deed7da1506f130b7b54234497bfa7ad6))

### 🐛 Bug Fixes

- fix(readme): fix mermaid diagram syntax for node labels with parentheses and slashes ([`ba3fe2c`](https://github.com/oceansync/opspilot/commit/ba3fe2c5e53d421fe4001720018b8e611098feb2))
- fix: spelling on ai dropdown ([`42d19e3`](https://github.com/oceansync/opspilot/commit/42d19e3bdd2c378765c6ab1b742e62092618e549))

### 🛠️ Maintenance & Refactoring

- docs(readme): format recruiter summary as bullet points for clean rendering ([`8261294`](https://github.com/oceansync/opspilot/commit/8261294b3c37646177b75791ebc912fc673e1d72))
- docs(readme): add CARL framework recruiter summary ([`9610abf`](https://github.com/oceansync/opspilot/commit/9610abfe50b951cd569d269585f3672c835886ec))
- refactor(cluster): transition database architecture from postgres/redis to sqlite and update deployment automation ([`a7ef8dc`](https://github.com/oceansync/opspilot/commit/a7ef8dc8c28ae7c6bb685b60d17f93993eee1284))
- docs(readme): update project description to production-grade website and document purpose and impact ([`34836ea`](https://github.com/oceansync/opspilot/commit/34836ea96018ae986ddb837730589aed9ac93b51))
- chore: add conventional commits precommit hook ([`14628d3`](https://github.com/oceansync/opspilot/commit/14628d3db2691dabd390c1f364c86b9a03ec5536))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.4] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- docs(readme): format recruiter summary as bullet points for clean rendering ([`8261294`](https://github.com/oceansync/opspilot/commit/8261294b3c37646177b75791ebc912fc673e1d72))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.3] - 2026-11-29

### 🐛 Bug Fixes

- fix(readme): fix mermaid diagram syntax for node labels with parentheses and slashes ([`ba3fe2c`](https://github.com/oceansync/opspilot/commit/ba3fe2c5e53d421fe4001720018b8e611098feb2))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.2] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- docs(readme): add CARL framework recruiter summary ([`9610abf`](https://github.com/oceansync/opspilot/commit/9610abfe50b951cd569d269585f3672c835886ec))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.1] - 2026-11-29

### 🛠️ Maintenance & Refactoring

- refactor(cluster): transition database architecture from postgres/redis to sqlite and update deployment automation ([`a7ef8dc`](https://github.com/oceansync/opspilot/commit/a7ef8dc8c28ae7c6bb685b60d17f93993eee1284))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.1.0] - 2026-11-29

### 🚀 Features

- feat(ci): add dependabot configuration for gomod and github-actions ([`7081a48`](https://github.com/oceansync/opspilot/commit/7081a48deed7da1506f130b7b54234497bfa7ad6))

### 🛠️ Maintenance & Refactoring

- docs(readme): update project description to production-grade website and document purpose and impact ([`34836ea`](https://github.com/oceansync/opspilot/commit/34836ea96018ae986ddb837730589aed9ac93b51))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.0.4] - 2026-11-24

### 🐛 Bug Fixes

- fix: spelling on ai dropdown ([`42d19e3`](https://github.com/oceansync/opspilot/commit/42d19e3bdd2c378765c6ab1b742e62092618e549))

### 🛠️ Maintenance & Refactoring

- chore: add conventional commits precommit hook ([`14628d3`](https://github.com/oceansync/opspilot/commit/14628d3db2691dabd390c1f364c86b9a03ec5536))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.0.3] - 2026-11-23

### 🛠️ Maintenance & Refactoring

- style: format HTML and CSS in web console UI ([`d18736b`](https://github.com/oceansync/opspilot/commit/d18736bffd5053f6b87a2b6678d2516e324dfe04))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.0.2] - 2026-11-23

### 🐛 Bug Fixes

- fix(ui): remove loading lock and allow spamming trigger outage for simultaneous faults ([`2ba8c7d`](https://github.com/oceansync/opspilot/commit/2ba8c7d9c9265ecec35ab0029c0e08e62db2021c))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.0.1] - 2026-11-23

### 🛠️ Maintenance & Refactoring

- docs: document commit conventions and enforce strict validation in CI ([`cfe87a7`](https://github.com/oceansync/opspilot/commit/cfe87a708b127b4814f4ede2906df0890f114686))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [v1.0.0] - 2026-11-23

### 🚀 Features

- feat: add automated semver versioning, changelog generation and GitHub release workflow ([`e66e028`](https://github.com/oceansync/opspilot/commit/e66e0284e760a01089d2378ecc4cb460f6916d8e))
- feat: swap pencil icon to green tick when AI agent completes ([`40f2c8b`](https://github.com/oceansync/opspilot/commit/40f2c8b63a4098b92bf048924ff85946747890a7))
- feat: Implement draggable topology nodes and panning functionality for enhanced user interaction ([`13af736`](https://github.com/oceansync/opspilot/commit/13af7366f0708bfabcb9177b2fbe9b587d96fe68))
- feat: Refactor try-demo layout for improved responsiveness and styling adjustments ([`2599afa`](https://github.com/oceansync/opspilot/commit/2599afaf0c6c4646d9fc94163010a29fda907b80))
- feat: Implement security headers for enhanced HTTP response security and update health check parameters in deployment ([`bbf12d5`](https://github.com/oceansync/opspilot/commit/bbf12d5e5ba03a17120ee23a5dd20af46a1f180a))
- feat: Add comprehensive agent and Gemini guidance documentation, update build arguments for Docker ([`5f9fe43`](https://github.com/oceansync/opspilot/commit/5f9fe43b8626e94aea1ccc44e8fdc83317aed096))
- feat: Add Discord webhook and OTLP configuration to deployment for enhanced telemetry and alerting ([`36dfec9`](https://github.com/oceansync/opspilot/commit/36dfec9f3bba3606ed1be2dafcf3360bb2bee5c9))
- feat: Enhance AI agent UI with new styles and functionality for incident triaging ([`daa28dd`](https://github.com/oceansync/opspilot/commit/daa28dd9a9303ddc992c8f917b4eb2e1dfd8b5af))
- feat: Update title and description in logo SVG, enhance styling for reliability console ([`be8baed`](https://github.com/oceansync/opspilot/commit/be8baed59609b867fcef71eeade9df4c0735bf45))
- feat: Implement AI-generated outage scenarios and enhance incident analysis with streaming reasoning ([`c156898`](https://github.com/oceansync/opspilot/commit/c1568988ce34faf50a4084bd971cb71cb4f5f78d))
- feat: Add reverse chronological sorting for incidents and implement fallback diagnosis for telemetry analysis ([`12efa74`](https://github.com/oceansync/opspilot/commit/12efa74f1b3fa7ede3067fe3ae0acf198e948ee4))
- feat: Implement telemetry publishing for incident updates and add refresh functionality after outages ([`4e636f6`](https://github.com/oceansync/opspilot/commit/4e636f60b56386c9074b691f9dbe7e4181a98f68))
- feat: Enhance incident display with severity and kind indicators, and improve JSON response formatting ([`d1323d7`](https://github.com/oceansync/opspilot/commit/d1323d77bab5112059fc511e7b3bb6f855857887))
- feat: Update incident display with improved layout and enhanced AI activity timeline ([`6268aa3`](https://github.com/oceansync/opspilot/commit/6268aa3a48fccda2647c6dea00ff643730e79173))
- feat: Enhance toast styling with improved colors and shadows for better visibility ([`16d6475`](https://github.com/oceansync/opspilot/commit/16d6475ac2231348fe091d8f8297976bd0a13984))
- feat: Adjust toast region position for improved visibility on the UI ([`2f4ce2a`](https://github.com/oceansync/opspilot/commit/2f4ce2a11d89d6790f149d94aabecfbcd8731a68))
- feat: Add AI reasoning and response details to incident analysis for enhanced insights ([`3042843`](https://github.com/oceansync/opspilot/commit/3042843111b2cc760b3989f8176f02cb11be432b))
- feat: Enhance incident analysis with detailed cause, impact, and recovery information ([`29c9fba`](https://github.com/oceansync/opspilot/commit/29c9fba77903d0b9efe2169f3162f321bc0d9276))
- feat: Improve GitHub link layout and accessibility with updated styling and added text ([`691d018`](https://github.com/oceansync/opspilot/commit/691d018e79240b5803633fcb7f7b900dd0bad91d))
- feat: Adjust shop card dimensions and enhance service group layout for improved UI presentation ([`5b6a684`](https://github.com/oceansync/opspilot/commit/5b6a6847b3d6f32833237471642dfc49d3fbfc70))
- feat: Update architecture visualization with dynamic link adjustments and responsive behavior ([`b5175d0`](https://github.com/oceansync/opspilot/commit/b5175d09f751c47dea568875e2823189461c91cf))
- feat: Enhance layout and styling for improved UI responsiveness and accessibility ([`004a160`](https://github.com/oceansync/opspilot/commit/004a160071ac0c050172d5bf45b05ace6c1c09f2))
- feat: Enhance GitHub link accessibility with aria-label and title attributes ([`04453a2`](https://github.com/oceansync/opspilot/commit/04453a247297788d88f3659b1f6dfabc5b49fb22))
- feat: Simplify incident reporting UI by reducing verbosity and enhancing AI analysis display ([`c37cc60`](https://github.com/oceansync/opspilot/commit/c37cc601bb3dd9fa9d25ec531177fb27560eb416))
- feat: Update store preview logic and adjust checkStore interval for improved performance ([`72aa158`](https://github.com/oceansync/opspilot/commit/72aa158f3ca7070736f8f8a22b43748d899934cb))
- feat: Add readiness probes for improved service health checks and include OpsPilot logo in UI ([`9a2e4ea`](https://github.com/oceansync/opspilot/commit/9a2e4ea629e23fa1f6e4a3fd5a8907f667710fb7))
- feat: Implement reverse proxy and multiple service deployments in Kubernetes ([`d7a0af8`](https://github.com/oceansync/opspilot/commit/d7a0af808db4ec1cc1c01ee248d4d23d3bae4d27))
- feat: Add server uptime tracking and display in build info section ([`84b53fd`](https://github.com/oceansync/opspilot/commit/84b53fd4c4c9fcf7d8a7ba70e369499c49f85c14))
- feat: Enhance demo controls and incident reporting UI with improved styling and AI evidence display ([`5ee89c1`](https://github.com/oceansync/opspilot/commit/5ee89c15e3a789118f725706a753e375c7077dc6))
- feat: Add GitHub link to the top links section in the UI ([`26e18f1`](https://github.com/oceansync/opspilot/commit/26e18f103a54e4c9e675db5d448273560f4b63f4))
- feat: Enhance incident reporting with AI evidence and fix plan details in UI ([`761da90`](https://github.com/oceansync/opspilot/commit/761da90aef7cbed7b11010a3090ef38e10782952))
- feat: Add build information API and display in UI ([`fa53b71`](https://github.com/oceansync/opspilot/commit/fa53b71626f89eaf38e5156c27d5a30d29157baa))
- feat: Implement incident reconciliation for recovered store pods and update UI accordingly ([`219e328`](https://github.com/oceansync/opspilot/commit/219e3284c217f90faadc54c76aa2328da2d05ff8))
- feat: Increase maximum desired replicas from 5 to 10 for demo-store deployment scaling ([`807f9b3`](https://github.com/oceansync/opspilot/commit/807f9b3e76012eae9a9b693b0fe54248b99beeeb))
- feat: Allow multiple outages to run concurrently and update UI accordingly ([`b8b8364`](https://github.com/oceansync/opspilot/commit/b8b83643f240b9cf9309952ee2a037aef864d180))
- feat: Implement mutex for outage injection to prevent concurrent executions and enhance user feedback with toast notifications ([`dd1a620`](https://github.com/oceansync/opspilot/commit/dd1a620948a67356071fa9fc15c28e36b9256f65))
- feat: Add readiness and liveness probes to opspilot deployment for improved health monitoring ([`d255951`](https://github.com/oceansync/opspilot/commit/d255951ede388dd8f87ae4f467932e70425f6ede))
- feat: Update incident rendering to display latest timeline and shorten cause description ([`ba399eb`](https://github.com/oceansync/opspilot/commit/ba399eb4c135b25cedc83cfdb71e51ba81333477))
- feat: Enhance topology visualization with animations and improved layout for Kubernetes workloads ([`5488b16`](https://github.com/oceansync/opspilot/commit/5488b164ee18fec142998cacd311ef3f71cfd4c6))
- feat: Update incident status handling and improve UI messaging for remediation outcomes ([`e483727`](https://github.com/oceansync/opspilot/commit/e48372751d5476ff5db4f00626b10562ab4dfd57))
- feat: Enhance OpsPilot with incident history management and AI integration ([`95e78b4`](https://github.com/oceansync/opspilot/commit/95e78b4700817f49eb2d35cd28f770ec4ee20db8))
- feat: remove dashboard sidebar ([`cb2c984`](https://github.com/oceansync/opspilot/commit/cb2c984d4d7454a2e680f850fecbdc85cd4fc23e))
- feat: compact operations sidebar ([`c3deed3`](https://github.com/oceansync/opspilot/commit/c3deed370f0a106952d1b50b62be3c04d9c0fa9c))
- feat: render live Kubernetes pod topology ([`d18b188`](https://github.com/oceansync/opspilot/commit/d18b188cddefe425d0151a8e3a9c86e351eb04c6))
- feat: add modern dark operations dashboard ([`9284012`](https://github.com/oceansync/opspilot/commit/9284012069e03889d429e0bde87bab92ec7f2849))
- feat: add initial web interface for Fieldworks Supply store ([`643f861`](https://github.com/oceansync/opspilot/commit/643f8614e8a00495eed8649fdea54949271139bb))
- feat: add real-time SSE topology UI and self-hosted K8s auto-deploy ([`725694f`](https://github.com/oceansync/opspilot/commit/725694f24e2a9abbb808b5ab1e0df677ad8167ff))
- feat: initial OpsPilot Go + K8s AI self-healing control plane ([`28490fb`](https://github.com/oceansync/opspilot/commit/28490fb2729fb0d4501014dfa629f878350f8f7d))

### 🐛 Bug Fixes

- fix: prevent incident activity panel from causing horizontal screen overflow ([`66053cd`](https://github.com/oceansync/opspilot/commit/66053cde485dd647592bb6d024dde3461f5cd784))
- fix: prevent trigger-outage button getting stuck in loading state ([`5d2054e`](https://github.com/oceansync/opspilot/commit/5d2054e24daa2878578c8f47fb1570f6001fc75d))
- fix: anchor AI agent inside topology container so it scrolls with target node ([`ce073f0`](https://github.com/oceansync/opspilot/commit/ce073f0460d4cdc9dcfb04045cae4f1d6add555f))
- fix: disable node dragging (keep pan), fix incident panel scroll, fix agent.go stale lines ([`9a86e23`](https://github.com/oceansync/opspilot/commit/9a86e23881d7f196a4aad9329f1c2f940f1bbfb9))
- fix: show only store pods in workload table ([`5f9cd45`](https://github.com/oceansync/opspilot/commit/5f9cd45665677f20457146c1bc10e71fd262c5b9))
- fix: keep outage button enabled during drills ([`78c7ee9`](https://github.com/oceansync/opspilot/commit/78c7ee9e936f797609286ceaa0fb127e2bd367a0))
- fix: color unavailable storefront status red ([`77d3a02`](https://github.com/oceansync/opspilot/commit/77d3a02a9db310dc836c0fb1d5d28e8c9b6c81a0))
- fix: reset outage button after bounded request ([`06be6bd`](https://github.com/oceansync/opspilot/commit/06be6bd107e75ac3996560a4a3e2132ce72aa38c))
- fix: keep topology cards inside the panel ([`2302b1c`](https://github.com/oceansync/opspilot/commit/2302b1c3954d583b5d086d3cc84291902dd87dab))
- fix: use cumulative outage recovery metrics ([`5a3c1e0`](https://github.com/oceansync/opspilot/commit/5a3c1e0738b76a97dd61e1bbbcdf6102c1e5ba33))
- fix: require live product readiness for healthy status ([`f534d8c`](https://github.com/oceansync/opspilot/commit/f534d8c6312753ed9ee5be3e6986572d2a017201))
- fix: allow storefront preview and clarify status ([`f2d97fa`](https://github.com/oceansync/opspilot/commit/f2d97fa81db7c3a957c0e0da91dffcffffee44a9))

### 🛠️ Maintenance & Refactoring

- refactor: remove all remnants and references of demo speed slider ([`a0ac713`](https://github.com/oceansync/opspilot/commit/a0ac713ade644873ffa09f5ecbc4176c75719c73))
- refactor: update UI layout and AI rate limit handling in server and web frontend ([`7b02683`](https://github.com/oceansync/opspilot/commit/7b02683261a48b566ff49767def2923b1670ae7e))
- fix agent choice and error payload formatting ([`87024c8`](https://github.com/oceansync/opspilot/commit/87024c8643a294475fe3314187ccc97bf1c9023b))
- fix position of activity panel ([`999397d`](https://github.com/oceansync/opspilot/commit/999397dfb5df70a9df735aae278453f6e9019fdd))
- Implement feature X to enhance user experience and optimize performance ([`7d8da10`](https://github.com/oceansync/opspilot/commit/7d8da10f9abe5ea4e10c34db65742a2a3f201e87))
- docs: Update demo usage instructions with access link to NovaStore ([`a282883`](https://github.com/oceansync/opspilot/commit/a282883765f86ddd2a42fbfe1d02cba6b5daf5fb))
- style: enhance styling and make sections clear ([`fafae6a`](https://github.com/oceansync/opspilot/commit/fafae6a8d353f333ed88c386398f57e3c2dd878a))
- fix margin on preview panel ([`3a95285`](https://github.com/oceansync/opspilot/commit/3a952851ee4077db96eb46ecdbe647fe1c1388ef))
- style: Refactor store column layout for improved responsiveness and dynamic column count ([`1d71bb7`](https://github.com/oceansync/opspilot/commit/1d71bb75270a96ca5e7f701b75f8a164944c6396))
- style: Update store column styles for improved layout and responsiveness ([`8145af3`](https://github.com/oceansync/opspilot/commit/8145af34379b756ec7919dbd86c4b934ce0bf969))
- Remove index.html file to streamline project structure and eliminate unused code. ([`ae0b901`](https://github.com/oceansync/opspilot/commit/ae0b9013f2c2390a9c4aa770342f76388a18d0d0))
- Update Go toolchain to 1.27.1 ([`699f18a`](https://github.com/oceansync/opspilot/commit/699f18a2cd97728855236f1fc2ed58b2901a7bb9))
- Add outage severity drills and live architecture topology ([`8fbc011`](https://github.com/oceansync/opspilot/commit/8fbc0110ab6658029d814c94fcf369abab4ace45))
- Clarify live outage demonstration for recruiters ([`28f122a`](https://github.com/oceansync/opspilot/commit/28f122ae639b78241a57ce32987dbe59f264c1d2))
- Gate outage recovery on replacement pod health ([`8814b71`](https://github.com/oceansync/opspilot/commit/8814b7168d10c4d52d859ca508d8dc1dfa5bf4f2))
- Add live store images, bag controls, and incident triage timeline ([`1286012`](https://github.com/oceansync/opspilot/commit/128601279607d03abd781bb97e37cc94d1c1676c))
- Add operational dashboard and separate NovaStore storefront ([`4ceab8e`](https://github.com/oceansync/opspilot/commit/4ceab8ecb682566f2bbb13941083121f014d3ea7))
- Deploy OpsPilot NovaStore control plane ([`09ff5aa`](https://github.com/oceansync/opspilot/commit/09ff5aa3824b8b317e8b93577cca1a7a98609813))
- perf: cache Go modules and build artifacts in Docker BuildKit ([`07c5a4f`](https://github.com/oceansync/opspilot/commit/07c5a4f01de148c571b6b6be959470a5e701bd04))
- ci: automate web asset embedding and k3s rollout on push ([`de5d2bd`](https://github.com/oceansync/opspilot/commit/de5d2bded5a27508261528fe4057f716575c9d4d))
- docs: add architecture README and HTTPS redirect middleware ([`85f171d`](https://github.com/oceansync/opspilot/commit/85f171d4501cd73276464430f14f31d0a4dd397c))

All notable changes to OpsPilot will be documented in this file.
This project follows [Semantic Versioning](https://semver.org/).
