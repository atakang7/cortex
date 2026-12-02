import { execFileSync } from 'node:child_process'
import { realpathSync } from 'node:fs'
import { createRequire } from 'node:module'
import { pathToFileURL } from 'node:url'

function git(cwd, ...args) {
  return execFileSync('git', args, { cwd, encoding: 'utf8' }).trim()
}

function importedCommits(cwd, revision) {
  const tips = git(cwd, 'log', '--merges', '--extended-regexp',
    '--grep=^git-subtree-dir: (runtime|extension)$',
    '--format=%(trailers:key=git-subtree-split,valueonly)', revision)
    .split(/\s+/).filter(value => /^[a-f0-9]{40}$/.test(value))
  return new Set(tips.length ? git(cwd, 'rev-list', ...tips).split('\n') : [])
}

export async function analyzeCommits(config, context) {
  const imported = importedCommits(context.cwd, 'HEAD')
  const require = createRequire(realpathSync(process.argv[1]))
  const analyzer = await import(pathToFileURL(require.resolve('@semantic-release/commit-analyzer')))
  return analyzer.analyzeCommits(config, {
    ...context,
    commits: context.commits.filter(commit => !imported.has(commit.hash)),
  })
}

// CI lints the source commits in a PR and skips commits brought in by subtree imports.
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [base, head] = process.argv.slice(2)
  const imported = importedCommits(process.cwd(), head)
  for (const commit of git(process.cwd(), 'rev-list', '--no-merges', base + '..' + head).split('\n')) {
    if (commit && !imported.has(commit)) console.log(commit)
  }
}
