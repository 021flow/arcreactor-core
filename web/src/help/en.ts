import type { Help } from './types';

const help: Help = {
  start: {
    title: 'Get started',
    lead: 'Connecting a repository and seeing your first run takes about five minutes. Finished steps are checked off.',
    done: 'You are all set. Every push and pull request is now checked automatically. Read only what you need below.',
    repo: 'Which repository would you like to use?',
    steps: [
      {
        key: 'connect',
        title: 'Connect a repository',
        text: 'Find your repository under **Add repository** and press **Enable**. The webhook that reports pushes and pull requests is added to GitHub for you.',
        action: 'Add repository',
        to: '/repos/add',
      },
      {
        key: 'workflow',
        title: 'Create a workflow',
        text: 'A workflow is a file that says what to run and when. Pick a starter that fits your project and press **Create on GitHub**. The editor opens with the file filled in, ready to commit.',
        action: 'Pick a starter',
        to: '/repos/{repo}/new',
      },
      {
        key: 'run',
        title: 'Get your first green run',
        text: 'After the commit, a new row appears in the run list. Open it to watch progress and logs live. A red result is fine: see [when a run fails](#failed), fix it and push again.',
        action: 'See the runs',
        to: '/repos/{repo}',
      },
      {
        key: 'pull',
        title: 'Check a pull request',
        text: 'Open a pull request from a branch. GitHub shows a check on it, and clicking that check brings you here.',
        action: 'See pull requests',
        to: '/repos/{repo}/pull-requests',
      },
    ],
  },
  sections: [
    {
      id: 'tour',
      title: 'Find your way around',
      lead: 'You go from large to small: repository, run, job, log.',
      blocks: [
        {
          table: {
            head: ['Page', 'What it is for'],
            rows: [
              [
                '[Home](/repos)',
                'The recent state of every repository. Each bar is one run: colour is the result, height is the duration.',
              ],
              [
                '[Runs](/repos/{repo})',
                'Filter a repository’s runs by event, status, branch and author. Pick a workflow on the left to see only its results.',
              ],
              [
                'Run',
                'The job graph, errors and warnings, tests, summaries and artifacts in one place. **Timeline** shows what took long.',
              ],
              ['Job', 'Logs, step by step. A failed step opens expanded.'],
              ['[Insights](/repos/{repo}/insights)', 'Success rate, durations and the steps that take the most time.'],
              ['[Tests](/repos/{repo}/tests)', 'Tests that fail often, run slowly or flip between pass and fail.'],
              ['[Agents](/runners)', 'What is running and what is waiting right now.'],
            ],
          },
        },
        { h: 'Status icons' },
        {
          status: [
            ['running', 'Running right now'],
            ['success', 'Everything passed'],
            ['failure', 'Something failed'],
            ['pending', 'Waiting for its turn or an earlier job'],
            ['blocked', 'Waiting for someone to approve it'],
            ['skipped', 'Did not match its conditions, or an earlier job failed'],
            ['killed', 'Canceled along the way'],
          ],
        },
      ],
    },
    {
      id: 'daily',
      title: 'Everyday tasks',
      blocks: [
        { h: 'When a run fails', id: 'failed' },
        {
          steps: [
            'Open the run. **Annotations** lists the files and lines that caused trouble. Click a file name to open that line on GitHub.',
            'For context, click **Log line N**. The log opens at that exact spot.',
            'If the code is wrong, fix it and push. A new run starts by itself.',
            'If it was a hiccup such as a dropped connection, choose **Re-run** → **Re-run failed jobs**. Jobs that passed are skipped.',
          ],
        },
        { h: 'Run something by hand', id: 'manual' },
        {
          p: 'Press **Run workflow** in the run list and pick a branch and a workflow. If the workflow asks for values, you enter them there. A workflow is listed only if its `when` includes `event: manual`.',
        },
        { h: 'Search the logs', id: 'logs' },
        {
          p: 'On a job page, press `/` and type. Collapsed steps are searched too. Clicking a line number puts that line in the address bar, so you can copy the link and send it to a colleague.',
        },
        { h: 'Approve a pull request', id: 'approve' },
        {
          p: 'Pull requests from people who are not allowed users do not run until you approve them, because their code would run on our machine. Review the changes, then press **Approve and run**. To skip approval for someone, add them to **Allowed users** in the [repository settings](/repos/{repo}/settings).',
        },
        { h: 'Get notified when it finishes', id: 'notify' },
        {
          p: 'On a run in progress, press **Notify when done**. You get a browser notification even while looking at another tab. Keep the arcreactor tab open.',
        },
        { h: 'Run on a schedule', id: 'cron' },
        {
          p: 'Open **Schedules** on the left, add a cron job and set its name, schedule and time zone. Put the same name in the workflow. The schedule `0 3 * * *` means 3 a.m. every day.',
        },
        {
          code: 'when:\n  - event: cron\n    cron: nightly   # must match the name of the cron job',
          name: '.woodpecker/nightly.yaml',
        },
        { h: 'Use secrets', id: 'secrets' },
        {
          p: 'Keep passwords and API keys out of the code: store them under [Secrets](/repos/{repo}/settings/secrets). Steps refer to them by name, and they are masked if they show up in a log. Expose them to pull requests only when you really need to.',
        },
        {
          code: 'steps:\n  - name: publish\n    image: alpine:3\n    environment:\n      API_KEY:\n        from_secret: api_key\n    commands:\n      - ./publish.sh   # the script reads $API_KEY',
        },
        { h: 'Take a break', id: 'pause' },
        {
          list: [
            'Skip a single commit: put `[SKIP CI]` in the commit message.',
            'Turn a workflow off: pick it on the left, open the **⋯** menu at the top right and choose **Disable workflow**. It stays off until you enable it, and past runs are kept.',
          ],
        },
      ],
    },
    {
      id: 'write',
      title: 'Write a workflow',
      lead: 'Each YAML file in the `.woodpecker/` folder of your repository is one job, named after the file.',
      blocks: [
        { h: 'The easy way: reuse one' },
        {
          p: 'Install, type check, lint, tests and build are all in there, with caching. This is enough for most projects. You need a lock file (`package-lock.json`, `pnpm-lock.yaml` or `yarn.lock`).',
        },
        { code: 'uses: arc/node-check\nwith:\n  node: 22', name: '.woodpecker/check.yaml' },
        { h: 'Write your own' },
        {
          code: `# When to run
when:
  - event: pull_request
  - event: push
    branch: main
  - event: manual

# Where to run
labels:
  pool: linux

# What to do: steps run from top to bottom
steps:
  - name: test
    image: node:22          # each step starts a new container from this image
    commands:
      - npm ci
      - npm test

  - name: build
    image: node:22          # files from earlier steps are still there
    commands:
      - npm run build`,
          name: '.woodpecker/check.yaml',
        },
        {
          table: {
            head: ['If you want to', 'Use'],
            rows: [
              ['Run after another job', '`depends_on: [test]` at the top level'],
              // eslint-disable-next-line no-template-curly-in-string -- 워크플로 문법이다
              ['Run once per version', '`matrix` with `NODE: [20, 22]`, and the image `node:${NODE}`'],
              [
                'Start a test database',
                '`services` with `name: mongo`, `image: mongo:7`. Steps reach it at `mongo:27017`',
              ],
              ['Run even after a failure', '`when: [{ status: [success, failure] }]` on the step'],
              ['Run only one at a time', '`concurrency: 1`, for jobs that must not overlap such as deployments'],
            ],
          },
        },
        { h: 'Ask for values', id: 'inputs' },
        {
          p: 'With `inputs`, the **Run workflow** dialog asks for values and passes them as environment variables of the same name.',
        },
        {
          code: `when:
  - event: manual

inputs:
  TARGET:
    description: Where should this go?
    options: [staging, production]
  DRY_RUN:
    description: Only show what would change
    type: boolean
    default: true

steps:
  - name: run
    image: alpine:3
    commands:
      - echo "target $TARGET, dry run $DRY_RUN"`,
          name: '.woodpecker/ops.yaml',
        },
      ],
    },
    {
      id: 'arc',
      title: 'The arc command: faster runs, better reports',
      lead: 'It is built into every step. Nothing to install, no secrets to set: just add a line to `commands`.',
      blocks: [
        { h: 'Cache: stop repeating installs', id: 'cache' },
        {
          p: 'It restores what was downloaded last time, runs your command and saves the result if it succeeds. The first run takes a little longer because it saves; later runs are faster.',
        },
        {
          code: 'commands:\n  - arc cache run --key "npm-$(arc hash package-lock.json)" --restore-key npm- --path ~/.npm -- npm ci',
        },
        {
          tip: 'Measure first. If installing is only a small part of "Steps that take the most time" in [Insights](/repos/{repo}/insights), splitting your tests will help more than a cache.',
        },
        { h: 'Artifacts: keep the output', id: 'artifacts' },
        {
          p: 'Build output and reports can be downloaded from the run. HTML reports open right in the browser. Other jobs can use them too.',
        },
        {
          code: 'commands:\n  - arc artifact upload dist ./dist      # keep it\n  - arc artifact download dist ./dist    # get it in another job',
        },
        { h: 'Test results and summaries', id: 'reports' },
        {
          p: 'Upload JUnit results and failed tests show up on the run, with trends on the **Tests** page. Summaries are free-form Markdown.',
        },
        { code: 'commands:\n  - arc test junit.xml\n  - echo "Bundle size $(du -sh dist | cut -f1)" | arc summary' },
        { h: 'Pass values between jobs', id: 'outputs' },
        {
          code: 'commands:\n  - arc output set version=1.4.2      # in the build job\n  - arc output get build/version      # in a job that waits for build',
        },
        { tip: 'Keep secrets out of summaries, outputs and artifacts. Unlike logs, they are not masked.' },
      ],
    },
    {
      id: 'keys',
      title: 'Keyboard shortcuts',
      blocks: [
        {
          keys: [
            [['Ctrl', 'K'], 'Jump to a repository, run or page by name or number (⌘ K on a Mac)'],
            [['/'], 'Go to the search box on this page'],
            [['Enter'], 'Next match in a log search. Hold Shift for the previous one'],
            [['?'], 'Open this help'],
            [['Esc'], 'Close a dialog or full screen'],
          ],
        },
      ],
    },
    {
      id: 'trouble',
      title: 'When something is off',
      blocks: [
        {
          faq: [
            {
              q: 'I pushed, but no run appeared',
              a: 'Check in this order. ① Does the branch have a YAML file in `.woodpecker/`? ② Do the event and branch match its `when`? Workflows made from a starter run on pull requests and on pushes to the default branch only. ③ Does the commit message contain `[SKIP CI]`? ④ Is the workflow turned off? It looks faded in the list on the left.',
            },
            {
              q: 'It is stuck on "Queued"',
              a: 'Only one job runs at a time, so it starts when the others are done. The queue on the [Agents](/runners) page shows what it is waiting for. If the queue is empty, look at `labels`. Use `pool: linux`; `pool: monitor` is reserved for checks that finish in seconds.',
            },
            {
              q: 'It says the run could not start because of a configuration problem',
              a: 'Open **Configuration errors** on the left of the run to see which file is wrong and why. Usually it is the indentation, the name after `uses`, or a missing required input.',
            },
            {
              q: 'It works on my computer but fails here',
              a: 'Steps can reach the web (ports 80 and 443) but not our internal network. If you need a database, start it with `services`. Each step gets up to 5 GB of memory and 4 CPUs. Exit code 137 usually means it ran out of memory.',
            },
            {
              q: 'I added a cache, but it says there is none ("캐시 없음")',
              a: 'That is normal the first time. A cache saved by a pull request is visible only to that pull request, so the first run on `main` after merging saves its own. From then on everyone builds on the cache of `main`. You can see what is stored on the [Caches](/repos/{repo}/caches) page.',
            },
            {
              q: 'My repository is missing from "Add repository"',
              a: 'Only repositories that belong to our organization and where you are an administrator on GitHub are listed. For a brand-new repository, also check in the organization settings on GitHub that this app has access.',
            },
            {
              q: 'Can I use my GitHub Actions files as they are?',
              a: 'No, the syntax is different. Turn each of the `jobs` into its own file, and `run` into `commands`. You do not need `actions/checkout`, because the code is fetched for you. Replace `actions/cache` and `actions/upload-artifact` with `arc cache` and `arc artifact`.',
            },
            {
              q: 'It ran for a long time and then stopped by itself',
              a: 'Every run has a time limit. It is 60 minutes by default, and you can raise it to 120 under **Timeout** in the [repository settings](/repos/{repo}/settings).',
            },
          ],
        },
      ],
    },
    {
      id: 'more',
      title: 'Learn more',
      blocks: [
        {
          list: [
            '[Workflow guide](https://github.com/021flow/arcreactor_core/blob/main/docs/workflows.md): every `arc` option, reusable workflows, retention and size limits (Korean)',
            '[Full workflow syntax](https://woodpecker-ci.org/docs/usage/workflow-syntax): the official documentation of Woodpecker CI, which this is built on',
            '[Server design and operations](https://github.com/021flow/arcreactor_core/blob/main/docs/hub.md): for whoever runs this server (Korean)',
          ],
        },
      ],
    },
  ],
};

export default help;
