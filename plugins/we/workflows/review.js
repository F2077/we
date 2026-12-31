export const meta = {
  name: 'review',
  description: 'Dimension reviewers read the review-dimensions skill briefs and report suspected issues in the diff; independent critics try to refute each one, and confirmed, rejected, unresolved and dropped findings all return for the main agent to reconcile.',
  phases: [
    { title: 'Report findings', detail: 'read-only reviewers report suspected issues: one merged core reviewer on a small diff, shards on a large one, plus the selected whole-diff dimensions' },
    { title: 'Challenge findings', detail: 'independent critics try to refute findings: core ones as soon as their reviewer finishes, other dimensions after the core reviewers; the two groups overlap' },
  ],
}

const MAX_AGENTS = 10
const MAX_SHARDS = 5
const SHARD_LINE_THRESHOLD = 400
const SHARD_FILE_THRESHOLD = 20
const SMALL_LINE_THRESHOLD = 150
const SMALL_FILE_THRESHOLD = 5

const CORE_DIMENSIONS = ['correctness', 'boundaries', 'proof']
const NON_CORE_DIMENSIONS = ['structure', 'docs', 'conciseness']
const ALL_DIMENSIONS = CORE_DIMENSIONS.concat(NON_CORE_DIMENSIONS)

// BEGIN DIMENSION_SETS (generated from dimension-sets.md in the review-dimensions skill; do not edit)
const DIMENSION_SETS = {
  'core': ['correctness', 'boundaries', 'proof'],
  'docs': ['docs', 'conciseness'],
  'structure': ['structure', 'correctness'],
  'tests': ['correctness', 'proof'],
  'full': ['correctness', 'boundaries', 'proof', 'structure', 'docs', 'conciseness'],
}
// END DIMENSION_SETS

const FINDINGS_SCHEMA = {
  type: 'object',
  required: ['verdict', 'findings', 'coverage'],
  properties: {
    verdict: { type: 'string', enum: ['PASS', 'FINDINGS'] },
    findings: {
      type: 'array',
      items: {
        type: 'object',
        required: ['severity', 'dimension', 'file', 'line', 'claim', 'evidence', 'suggestedFix'],
        properties: {
          severity: { type: 'string', enum: ['blocking', 'non-blocking'] },
          dimension: { type: 'string', enum: ALL_DIMENSIONS },
          file: { type: 'string' },
          line: { type: 'integer' },
          claim: { type: 'string' },
          evidence: { type: 'string' },
          suggestedFix: { type: 'string' },
        },
      },
    },
    coverage: {
      type: 'object',
      required: ['filesRead', 'linesRead', 'unreadable'],
      properties: {
        filesRead: { type: 'integer' },
        linesRead: { type: 'integer' },
        unreadable: { type: 'array', items: { type: 'string' } },
      },
    },
  },
}

const VERDICT_SCHEMA = {
  type: 'object',
  required: ['verdict', 'citation', 'reasoning'],
  properties: {
    verdict: { type: 'string', enum: ['AGREE', 'DISAGREE_EVIDENCE', 'DISAGREE_CONCERN'] },
    citation: { type: 'string' },
    reasoning: { type: 'string' },
  },
}

const SIZE_SCHEMA = {
  type: 'object',
  required: ['changedLines', 'files'],
  properties: {
    changedLines: { type: 'integer' },
    files: { type: 'array', items: { type: 'string' } },
  },
}

const input = args || {}
if (!input.diffRange || !input.baseBranch) {
  throw new Error('we review workflow needs args.diffRange and args.baseBranch; the main agent calls it as a review tool during build and passes them together with criteria, changedPaths, changedLines, diffText, simplifyAgent, dimensionSet and skillDir. This workflow is the flow\'s engine, not a standalone command: the agent assembles the args for each review round per references/review.md')
}
if (/\s/.test(String(input.diffRange)) || /\s/.test(String(input.baseBranch))) {
  throw new Error('we review workflow args.diffRange and args.baseBranch must be literal git revisions or ranges (for example master...HEAD, <sha>..HEAD or HEAD), not prose; see references/review.md')
}
const skillDir = typeof input.skillDir === 'string' && input.skillDir.trim() ? input.skillDir.trim().replace(/[\\/]+$/, '') : ''
if (!skillDir) {
  throw new Error('we review workflow needs args.skillDir: load the review-dimensions skill and pass the base directory it reports, so reviewers can read SKILL.md and references/<dimension>.md beside it')
}
const setName = Object.keys(DIMENSION_SETS)
const dimensionSet = typeof input.dimensionSet === 'string' ? input.dimensionSet.trim() : ''
if (!dimensionSet) {
  throw new Error('we review workflow needs args.dimensionSet: one of ' + setName.join(', '))
}
if (!Object.prototype.hasOwnProperty.call(DIMENSION_SETS, dimensionSet)) {
  throw new Error('we review workflow got unknown dimension set "' + dimensionSet + '"; valid dimension sets are ' + setName.join(', '))
}
const selectedDimensions = ALL_DIMENSIONS.filter((d) => DIMENSION_SETS[dimensionSet].includes(d))
const coreDimensions = CORE_DIMENSIONS.filter((d) => selectedDimensions.includes(d))
const nonCoreDimensions = NON_CORE_DIMENSIONS.filter((d) => selectedDimensions.includes(d))
const diffRange = input.diffRange
const baseBranch = input.baseBranch
const criteriaText =
  typeof input.criteria === 'string' && input.criteria.trim()
    ? input.criteria
    : input.criteria
      ? JSON.stringify(input.criteria)
      : 'none provided'
const changedPaths = (Array.isArray(input.changedPaths) ? input.changedPaths : []).filter((p) => typeof p === 'string' && p)
const simplifyAgent = input.simplifyAgent === true
// The main agent already measured the diff when the review round starts; a provided count skips the scout agent.
const providedLines = Number.isInteger(input.changedLines) && input.changedLines >= 0 ? input.changedLines : null
// On a small diff the main agent passes the diff text itself, so no reviewer re-fetches it.
const diffText = typeof input.diffText === 'string' && input.diffText.trim() ? input.diffText : null

const DIFF_CONTEXT =
  `Review the diff ${diffRange} (base branch ${baseBranch}) of this repository. ` +
  `Acceptance criteria from the plan: ${criteriaText}. ` +
  `Expected changed paths: ${changedPaths.length ? changedPaths.join(', ') : 'not provided'}. ` +
  (diffText
    ? `The diff itself is below; do not re-fetch it. Read the changed files and their direct callers for context.\n${diffText}\n`
    : '')

const SIMPLIFIER_OVERRIDE =
  ' You are spawned as a code-simplifier agent, but in this workflow you are strictly read-only and report-only: ' +
  'never apply a fix, never edit a file, never run a mutating command, even if your default instructions say to simplify and apply. ' +
  'The main agent applies approved fixes after disposition.'

function skillInstruction(refs, fallbackDimension) {
  const files = refs.map((r) => `${skillDir}/references/${r}.md`).join(' and ')
  return (
    `Before reviewing, Read ${skillDir}/SKILL.md and follow its shared review discipline, finding shape and severity rubric. ` +
    `Then Read and follow the assigned dimension brief: ${files}. ` +
    'Read no dimension brief that was not assigned. ' +
    `If SKILL.md or an assigned brief cannot be read, return verdict FINDINGS with one blocking finding at file "<unreadable path>", line 1, dimension "${fallbackDimension}", ` +
    'claiming the assigned review brief is unreadable, with evidence naming the path that failed and suggestedFix checking args.skillDir. '
  )
}

function reviewerCall(unit) {
  const opts = { label: `reviewer:${unit.label}`, phase: 'Report findings', schema: FINDINGS_SCHEMA }
  const refs = unit.dimension ? [unit.dimension] : unit.core ? coreDimensions : [unit.kind]
  let prompt = DIFF_CONTEXT + skillInstruction(refs, refs[0])
  if (unit.core) {
    prompt += `Cover only these dimension(s): ${refs.join(', ')}. Tag each finding with its dimension. `
  }
  if (unit.files) {
    prompt += `Restrict your reading to these files and their direct callers: ${unit.files.join(', ')}.`
  } else {
    prompt += 'Read the whole diff. '
  }
  if (unit.kind === 'structure' && simplifyAgent) {
    opts.agentType = 'code-simplifier:code-simplifier'
    prompt += SIMPLIFIER_OVERRIDE
  }
  return agent(prompt, opts)
}

function baseName(path) {
  const parts = String(path).split(/[\\/]/)
  return parts[parts.length - 1] || path
}

function criticPrompt(finding) {
  return (
    'You are an independent critic of one code-review finding, not its author and not the reviewer. Try to REFUTE it. ' +
    `Before judging, Read ${skillDir}/SKILL.md and ${skillDir}/references/${finding.dimension}.md and follow the critic discipline and read-only rules. ` +
    `The dimension is ${finding.dimension}. The finding: at ${finding.file}:${finding.line}, "${finding.claim}". The reviewer's evidence: "${finding.evidence}". ` +
    `The diff under review is ${diffRange} (base branch ${baseBranch}). ` +
    'Read the named line, its direct callers and the relevant tests yourself; where a read-only command can falsify or confirm the claim (running a test, a grep, a small reproduction), run it and judge from its output, not from how the code reads. ' +
    'Return exactly one verdict: AGREE when the claim holds, DISAGREE_EVIDENCE when it does not, DISAGREE_CONCERN when the evidence settles it neither way, each with the citation the skill requires.'
  )
}

let fileList = changedPaths
let changedLines = providedLines
let scoutUsed = 0
if (changedLines === null && fileList.length <= SHARD_FILE_THRESHOLD) {
  const size = await agent(
    `Read-only scout: in this repository run git diff --shortstat ${diffRange} and git diff --name-only ${diffRange} (base branch ${baseBranch}). ` +
      'Return changedLines as insertions plus deletions from the shortstat, and files as the changed path list. ' +
      'Run no mutating command. If a command fails, return changedLines -1 and an empty files list.',
    { label: 'scout:diff-size', phase: 'Report findings', effort: 'low', schema: SIZE_SCHEMA },
  )
  scoutUsed = 1
  if (size) {
    // A failed scout reports -1; treating it as a measured 0 would pass a large diff off as small.
    changedLines = Number.isInteger(size.changedLines) && size.changedLines >= 0 ? size.changedLines : null
    if (!fileList.length && Array.isArray(size.files)) {
      fileList = size.files.filter((p) => typeof p === 'string' && p)
    }
  } else {
    log('diff-size scout died; the sharding decision falls back to the file count alone')
  }
}

const needsShards = fileList.length > SHARD_FILE_THRESHOLD || (changedLines !== null && changedLines > SHARD_LINE_THRESHOLD)
const smallDiff = !needsShards && changedLines !== null && changedLines <= SMALL_LINE_THRESHOLD && fileList.length <= SMALL_FILE_THRESHOLD

let coreUnits = []
if (coreDimensions.length) {
  if (smallDiff) {
    coreUnits = [{ label: 'core', core: true }]
    log(`small diff (${changedLines} lines, ${fileList.length} files): one merged core reviewer for ${coreDimensions.join(', ')}`)
  } else if (needsShards && fileList.length) {
    const shardCount = Math.min(MAX_SHARDS, Math.max(2, Math.ceil(fileList.length / 10)))
    const chunkSize = Math.ceil(fileList.length / shardCount)
    for (let i = 0; i < fileList.length; i += chunkSize) {
      coreUnits.push({ label: `shard-${coreUnits.length + 1}`, core: true, files: fileList.slice(i, i + chunkSize) })
    }
    log(`diff is large (${changedLines === null ? 'unknown lines' : changedLines + ' lines'}, ${fileList.length} files): ${coreUnits.length} core shard reviewer(s) for ${coreDimensions.join(', ')}`)
  } else {
    if (needsShards) log('diff is large but no file list is available to shard; core reviewers read the whole diff')
    coreUnits = coreDimensions.map((d) => ({ label: d, core: true, dimension: d }))
  }
}

const units = [
  ...coreUnits,
  ...nonCoreDimensions.map((d) => ({ label: d, core: false, kind: d })),
]

const reviewerCount = units.length
const criticBudget = Math.max(0, MAX_AGENTS - reviewerCount - scoutUsed)
log(`reviewing ${diffRange} with dimension set ${dimensionSet} (${selectedDimensions.join(', ')}): ${reviewerCount} reviewer(s), up to ${criticBudget} critic(s) within the ${MAX_AGENTS}-agent budget`)

const reviewers = []
const gaps = []
const confirmed = []
const rejected = []
const unresolved = []
const dropped = []
const seen = new Set()
let criticSlots = criticBudget

let coreDoneResolve
const coreDone = new Promise((resolve) => {
  coreDoneResolve = resolve
})
let corePending = coreUnits.length
if (!corePending) coreDoneResolve()

const run = pipeline(
  units,
  async (unit) => {
    try {
      return await reviewerCall(unit)
    } catch (err) {
      return null
    }
  },
  async (review, unit) => {
    let coreSettled = false
    const settleCore = () => {
      if (unit.core && !coreSettled) {
        coreSettled = true
        corePending -= 1
        if (!corePending) coreDoneResolve()
      }
    }
    try {
      if (!review) {
        gaps.push(unit.label)
        return
      }
      reviewers.push({ label: unit.label, verdict: review.verdict, coverage: review.coverage })
      log(`${unit.label} done: ${review.findings.length} finding(s)`)
      if (!unit.core) await coreDone
      const fresh = []
      for (const f of review.findings) {
        const key = `${f.file}:${f.line}`
        if (seen.has(key)) {
          // A second claim at the same file:line is not silently discarded: it returns
          // dropped so the main agent still sees and validates it (no silent caps).
          dropped.push({ ...f, reviewer: unit.label, core: unit.core, reason: 'duplicate file:line; the main agent validates it' })
          continue
        }
        seen.add(key)
        fresh.push({ ...f, reviewer: unit.label, core: unit.core })
      }
      const taken = fresh.slice(0, criticSlots)
      criticSlots -= taken.length
      for (const f of fresh.slice(taken.length)) {
        dropped.push({
          ...f,
          reason: unit.core
            ? 'critic budget exhausted; the main agent validates it'
            : 'non-core finding beyond the critic budget; the main agent validates it',
        })
      }
      settleCore()
      if (!taken.length) return
      log(`${taken.length} critic(s) challenging ${unit.label}'s findings`)
      const verdicts = await parallel(
        taken.map((f) => () =>
          agent(criticPrompt(f), { label: `critic:${baseName(f.file)}:${f.line}`, phase: 'Challenge findings', schema: VERDICT_SCHEMA }),
        ),
      )
      verdicts.forEach((v, i) => {
        const f = taken[i]
        if (!v) {
          unresolved.push({ ...f, critic: null, reason: 'critic died; the main agent decides' })
          return
        }
        const item = { ...f, verdict: v.verdict, citation: v.citation, reasoning: v.reasoning }
        if (v.verdict === 'AGREE') confirmed.push(item)
        else if (v.verdict === 'DISAGREE_EVIDENCE') rejected.push(item)
        else unresolved.push(item)
      })
    } finally {
      settleCore()
    }
  },
)
await run

if (gaps.length) log(`reviewer(s) died and left coverage gaps: ${gaps.join(', ')}; the main agent must fill them, never read them as PASS`)
if (dropped.length) log(`${dropped.length} finding(s) dropped (critic budget or duplicate file:line) return unverified; the main agent validates them itself`)

return { confirmed, rejected, unresolved, reviewers, gaps, dropped }
