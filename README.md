# Facet

[![Join the Facet HQ Discord](https://img.shields.io/badge/Discord-Join%20Facet%20HQ-5865F2?logo=discord&logoColor=white)](https://discord.gg/XD8eUudnmf)
[![Latest version](https://img.shields.io/github/v/tag/jesposito/Facet?color=blueviolet&label=version&sort=semver)](https://github.com/jesposito/Facet/tags)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Docker image](https://img.shields.io/badge/docker-ghcr.io%2Fjesposito%2Ffacet-2496ED?logo=docker&logoColor=white)](https://github.com/jesposito/Facet/pkgs/container/facet)
[![Build](https://img.shields.io/github/actions/workflow/status/jesposito/Facet/docker-publish.yml?branch=main&label=build)](https://github.com/jesposito/Facet/actions)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte 5](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev)
[![Self-hosted](https://img.shields.io/badge/self--hosted-friendly-2ea44f?logo=docker&logoColor=white)](docs/SETUP.md)

**Every side of you. Your way.**

Facet is a personal website you host yourself: your profile, work history, projects, writing and talks in one place, with a different **view** for each audience. A recruiter sees your employment history. A conference organiser sees your talks. A client sees case studies and testimonials. You write everything once.

Your content lives in a SQLite database and an uploads folder on your own machine. You can run Facet without a cloud account. See [Security and privacy](docs/SECURITY.md#what-leaves-your-server) for what optional integrations send out.

**Prefer managed hosting?** [Facet Cloud at get-facet.com](https://get-facet.com) hosts your portfolio, courses and newsletter. On Studio and Creator, you can sell courses, downloads and memberships through your own Stripe account.

## What it does

- **Facets**: pages such as a résumé, client proposal or project collection, each with its own address, content and presentation. Share a page on its own, add it to site navigation, or use it both ways ([examples](docs/FACETS.md))
- **Visibility you control**: public, unlisted views behind share links that can expire, password-protected views, and private items
- **Content**: experience, projects, education, certifications, awards, skills, posts, talks, testimonials and your own custom sections
- **Project experiences**: turn a project into a case study, video course or code walkthrough
- **Imports**: pull projects from GitHub, or turn an existing résumé into structured content
- **Optional AI**, using your own Anthropic, OpenAI, compatible or local Ollama provider: a writing assistant, résumé import, GitHub summaries and tailored résumé PDFs
- **Testimonials, comments and a newsletter**, moderated by you
- **Feeds and portability**: RSS, an iCal file of your talks, a sitemap, JSON/YAML export, and a scoped REST API with signed webhooks
- **Two-factor sign-in**, built-in daily backups, and interface translations including German, Elvish, Klingon and LOLcat
- **Room to make up fake people, like some kind of weirdie**: the built-in demo profile belongs to a 900-year-old Time Lord

Newer areas, notably payments, courses and the newsletter, have limits worth reading about first. The [roadmap](docs/ROADMAP.md) lists what works and what doesn't yet.

## Try it

**On Unraid**, open **Apps** and search for **Facet**. See the [Community Applications listing](https://ca.unraid.net/apps/facet-11zmq0c0es5y3k) and [Unraid setup guide](docs/SETUP.md#option-4-unraid).

**On other Docker hosts**, run Facet locally:

```bash
docker run -d --name facet -p 127.0.0.1:8080:8080 \
  -v facet-data:/data -v facet-uploads:/uploads \
  ghcr.io/jesposito/facet:3
```

Facet creates an `admin@example.com` account with a random password in `/data/.admin-credentials` (mode `0600`), not in the log. Read it with `docker exec -u facet facet cat /data/.admin-credentials`, then open http://localhost:8080/admin and sign in. Change the password under **Settings**, then delete the handoff file with `docker exec -u facet facet rm /data/.admin-credentials`. The demo toggle in the admin header loads a complete sample site to explore.

To keep Facet running properly, with your own email as the login, a domain and backups, follow the [install guide](docs/SETUP.md).

## Self-hosted Facet and Facet Cloud

This repository contains **self-hosted Facet**, the free MIT-licensed app you run on your own server. [Facet Cloud](https://get-facet.com) is a separate managed service with its own features, plans and help centre. If you want to charge for courses, see [how to sell a course on Facet Cloud](https://get-facet.com/help/en/sell-a-course) and [compare plans](https://get-facet.com/pricing).

## Documentation

**Running Facet:** [Install and first login](docs/SETUP.md) · [Configuration](docs/CONFIGURATION.md) · [Putting it on the internet](docs/SELF-HOSTING-GUIDE.md) · [Upgrades, backups and recovery](docs/UPGRADE.md) · [Security and privacy](docs/SECURITY.md) · [Troubleshooting](docs/TROUBLESHOOTING.md)

**Using Facet:** [Features](docs/FEATURES.md) · [Project experiences](docs/experiences/README.md) · [Media](docs/MEDIA.md) · [Newsletter, payments and courses](docs/AUDIENCE.md) · [AI features](docs/AI_FEATURES.md) · [API and webhooks](docs/API.md)

**Working on Facet:** [Contributing](CONTRIBUTING.md) · [Development guide](docs/DEV.md) · [Architecture](docs/ARCHITECTURE.md) · [Design principles](docs/DESIGN.md) · [Translations](CONTRIBUTING_TRANSLATIONS.md)

The [documentation index](docs/README.md) lists every page.

## Built with

Go and [PocketBase](https://pocketbase.io/) with SQLite on the backend, [SvelteKit](https://svelte.dev/docs/kit) and Tailwind CSS on the frontend, and [Caddy](https://caddyserver.com/) in front, all in one container. For development on Linux, `make dev` starts everything with hot reload. See the [development guide](docs/DEV.md).

## Support the project

If Facet saves you time or helps your career, you can [buy me a coffee](https://buymeacoffee.com/jesposito). Bug reports, ideas and pull requests are just as welcome: open an [issue](https://github.com/jesposito/Facet/issues) or say hello on [Discord](https://discord.gg/XD8eUudnmf).

## Licence and credits

MIT. See [LICENSE](LICENSE). Bundled third-party code keeps its own licence notices, for example in [`frontend/vendor`](frontend/vendor).

Built by [jesposito](https://github.com/jesposito), on the shoulders of PocketBase, SvelteKit, Caddy and too much coffee.
