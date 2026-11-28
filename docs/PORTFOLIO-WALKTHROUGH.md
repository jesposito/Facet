# Self-host a portfolio and share a separate résumé with Facet

A portfolio and a résumé can start with the same projects, then serve different readers. In this walkthrough Samira Ellis, a fictional learning designer, publishes two projects on a public portfolio. Her unlisted résumé shows one of those projects alongside a role that's relevant to the job. Editing the shared project updates both pages.

Facet is a free, MIT-licensed app that runs in one Docker container. The database and uploads stay in folders you control.

## Start Facet locally

Run this on a Docker host to try it from that machine.

```bash
docker run -d --name facet -p 127.0.0.1:8080:8080 \
  -v facet-data:/data -v facet-uploads:/uploads \
  ghcr.io/jesposito/facet:3
```

Once Facet starts, read the generated admin email and password with `docker exec -u facet facet cat /data/.admin-credentials`. Open `http://localhost:8080/admin`, sign in, and change the password in Settings. Then remove the handoff file with `docker exec -u facet facet rm /data/.admin-credentials`. For a durable install, set your admin email and plan backups for both volumes. [Full setup guide](SETUP.md)

## Publish selected work

Set up your profile and add a couple of projects. Under **Facets**, create a page called **Selected work** and set it to **Public**. In the Projects section, choose the two items you'd like people to see. Save the page and open its address while signed out.

![Samira's public portfolio with two learning design projects](images/facet-public-portfolio.webp)

The example shows a volunteer field guide and a branching practice session. Both use the same project records you manage in the admin dashboard.

## Share a résumé

Create another Facet called **Recruiter résumé**. Choose the field guide again and add the relevant experience to the page. Give the page a headline and short introduction for the role. Set it to **Unlisted** and save. Open its sharing section and generate a link. You can set an expiry or use limit.

![Samira's unlisted résumé with one role and the shared field guide project](images/facet-unlisted-resume.webp)

Try the bare page address and the full share link in a signed-out window. The bare address should deny access. The share link should show the résumé. Anyone holding a working link can forward it. Before sending, review your homepage and other public pages too. Access settings on one Facet won't hide content you published elsewhere.

The screenshots come from the self-hosted 3.8.13 image with fictional example content. [Project and source code](https://github.com/jesposito/Facet)
