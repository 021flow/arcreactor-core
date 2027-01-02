# GitHub activity reactor

![Live example](https://raw.githubusercontent.com/021flow/arcreactor-core/reactor-card/activity.svg)

Fork the project into a personal account. In Actions, enable workflows, select **Activity reactor** and run it once on the default branch. To display a different user or run under an organization, set the Actions repository variable `REACTOR_LOGIN` to a GitHub username. The workflow needs permission to write the generated file to the dedicated `reactor-card` branch. It uses the built-in GitHub token.

Replace both placeholders below and paste into your profile README.

```md
[![My GitHub activity](https://raw.githubusercontent.com/OWNER/REPO/reactor-card/activity.svg)](https://github.com/021flow/arcreactor-core)
```

The scheduled refresh runs daily at 02:18 UTC. Brightness follows the last seven calendar days of contributions. Each streak day adds a bolt, up to twelve. Today may still be in progress. A public PR authored by the user and merged in the past 168 hours activates a pulse unless reduced motion is requested. GitHub image caching can delay updates.

For a local preview, run `node scripts/activity.mjs USERNAME /tmp/activity.svg` with Node 24 and authenticated GitHub CLI. The calendar uses data visible to that CLI account. Inspect the totals before publishing a locally generated card.
