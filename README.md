# Aven research

Digital cash with evolving security and controlled agent payments.

Preliminary research proposal: no live network, token offering, or audited implementation. Name and ticker are provisional.

- [Website](https://osalumense.github.io/aven-research/)
- [Technical white paper v0.3](docs/whitepaper.md)
- [Archived concept paper v0.2](docs/archive/whitepaper-v0.2.md)
- [Interactive app concept](https://osalumense.github.io/aven-research/app-blueprint.html)
- [Why Aven / launch copy](docs/announcement.md)

## Local preview

Run `python3 -m http.server 8000` and open http://localhost:8000. No dependencies or build step.

## Contributing

Open an issue with the assumption being challenged, relevant prior work, and a suggested experiment. Useful areas: post-quantum authorization, account migration, delegation, consensus costs, and economic feasibility.

## Publication

GitHub Actions deploys the static site to GitHub Pages on pushes to main. White paper content is available as Markdown and accessible HTML. Edit `docs/whitepaper.md` and run `python3 scripts/render-whitepaper.py` to regenerate the HTML edition. Run `python3 -m unittest discover -s scripts -p 'test_*.py'` to check document rendering and navigation. Deployment runs both the renderer and these checks. The architecture figure and companion app concept are included in publication.

## Reuse

No open-source license has been selected yet. Public visibility alone does not grant a general reuse license.

## Cosmos SDK prototype

The [local prototype](prototype/README.md) implements signed transfers, agent spending policies, revocation, and Ed25519-to-ML-DSA-65 owner rotation on Cosmos SDK/IAVL storage. Run `go run ./cmd/aven-demo` inside `prototype/`. It is an in-process application harness, not a validator network or deployed currency.
