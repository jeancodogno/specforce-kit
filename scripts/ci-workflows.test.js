const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const ROOT = path.resolve(__dirname, '..');
const CI_WORKFLOW_PATH = path.join(ROOT, '.github', 'workflows', 'ci.yml');
const RELEASE_WORKFLOW_PATH = path.join(ROOT, '.github', 'workflows', 'release.yml');

function readWorkflow(filePath) {
    return fs.readFileSync(filePath, 'utf8');
}

function extractUses(content, action) {
    const escaped = action.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const regex = new RegExp(`uses:\\s*${escaped}@([^\\s#]+)`, 'g');
    const refs = [];
    let match;
    while ((match = regex.exec(content)) !== null) {
        refs.push(match[1]);
    }
    return refs;
}

function extractJobBlock(content, jobName) {
    const lines = content.split(/\r?\n/);
    const jobsIndex = lines.findIndex((line) => /^jobs:\s*$/.test(line));
    assert.notEqual(jobsIndex, -1, 'workflow must define a top-level jobs section');

    const startPattern = new RegExp(`^  ${jobName}:\\s*$`);
    let startIndex = -1;
    for (let i = jobsIndex + 1; i < lines.length; i++) {
        if (startPattern.test(lines[i])) {
            startIndex = i;
            break;
        }
    }
    assert.notEqual(startIndex, -1, `workflow must define job "${jobName}"`);

    let endIndex = lines.length;
    for (let i = startIndex + 1; i < lines.length; i++) {
        if (/^[^\s#]/.test(lines[i]) || /^  [^\s#]/.test(lines[i])) {
            endIndex = i;
            break;
        }
    }

    return lines.slice(startIndex, endIndex).join('\n');
}

function extractSteps(jobBlock) {
    const lines = jobBlock.split(/\r?\n/);
    const stepsIndex = lines.findIndex((line) => /^    steps:\s*$/.test(line));
    assert.notEqual(stepsIndex, -1, 'job must define a steps section');

    const steps = [];
    let current = null;

    for (let i = stepsIndex + 1; i < lines.length; i++) {
        const line = lines[i];
        if (/^    [^\s#]/.test(line)) {
            break;
        }
        if (/^      - /.test(line)) {
            if (current) {
                steps.push(current.join('\n'));
            }
            current = [line];
        } else if (current) {
            current.push(line);
        }
    }

    if (current) {
        steps.push(current.join('\n'));
    }

    return steps;
}

function assertActionVersion(workflowName, content, action, expectedVersion) {
    const refs = extractUses(content, action);
    assert.ok(refs.length > 0, `${workflowName} must use ${action}`);
    for (const ref of refs) {
        assert.equal(
            ref,
            expectedVersion,
            `${workflowName} uses ${action}@${ref}; expected ${action}@${expectedVersion}`
        );
    }
}

// --- Action version upgrades (Node 20 / CodeQL v3 deprecation) ---

test('ci.yml uses upgraded Node 24-compatible actions and CodeQL upload-sarif v4', () => {
    const ci = readWorkflow(CI_WORKFLOW_PATH);

    assertActionVersion('ci.yml', ci, 'actions/checkout', 'v7');
    assertActionVersion('ci.yml', ci, 'actions/setup-go', 'v7');
    assertActionVersion('ci.yml', ci, 'actions/setup-node', 'v7');
    assertActionVersion('ci.yml', ci, 'github/codeql-action/upload-sarif', 'v4');
});

test('release.yml uses upgraded Node 24-compatible actions', () => {
    const release = readWorkflow(RELEASE_WORKFLOW_PATH);

    assertActionVersion('release.yml', release, 'actions/checkout', 'v7');
    assertActionVersion('release.yml', release, 'actions/setup-go', 'v7');
    assertActionVersion('release.yml', release, 'actions/setup-node', 'v7');
});

// --- CI security job isolation & SARIF upload ---

test('ci.yml security job runs gosec and govulncheck as separate steps with non-cancelled guard', () => {
    const ci = readWorkflow(CI_WORKFLOW_PATH);
    const securityJob = extractJobBlock(ci, 'security');
    const steps = extractSteps(securityJob);

    const gosecIndex = steps.findIndex(
        (step) => /\bgosec\b/.test(step) && !/\bgovulncheck\b/.test(step)
    );
    assert.notEqual(
        gosecIndex,
        -1,
        'ci.yml security job must have a dedicated gosec step separate from govulncheck'
    );
    assert.match(
        steps[gosecIndex],
        /results\.sarif/,
        'ci.yml gosec step must output results.sarif'
    );

    const govulncheckIndex = steps.findIndex(
        (step) => /\bgovulncheck\b/.test(step) && !/\bgosec\b/.test(step)
    );
    assert.notEqual(
        govulncheckIndex,
        -1,
        'ci.yml security job must have a dedicated govulncheck step separate from gosec'
    );
    assert.match(
        steps[govulncheckIndex],
        /if:\s*\$\{\{\s*!cancelled\(\)\s*\}\}/,
        'ci.yml govulncheck step must use if: ${{ !cancelled() }} so both scanners always execute'
    );
});

test('ci.yml security job uploads SARIF conditionally when not cancelled and results.sarif exists', () => {
    const ci = readWorkflow(CI_WORKFLOW_PATH);
    const securityJob = extractJobBlock(ci, 'security');
    const steps = extractSteps(securityJob);

    const uploadStep = steps.find((step) =>
        /uses:\s*github\/codeql-action\/upload-sarif@/.test(step)
    );
    assert.ok(uploadStep, 'ci.yml security job must include an Upload SARIF step');
    assert.match(
        uploadStep,
        /uses:\s*github\/codeql-action\/upload-sarif@v4/,
        'ci.yml Upload SARIF step must use github/codeql-action/upload-sarif@v4'
    );
    assert.match(
        uploadStep,
        /if:\s*\$\{\{\s*!cancelled\(\)\s*&&\s*hashFiles\('results\.sarif'\)\s*!=\s*''\s*\}\}/,
        "ci.yml Upload SARIF step must use if: ${{ !cancelled() && hashFiles('results.sarif') != '' }}"
    );
});

// --- Release verify job mandatory security scanning ---

test('release.yml verify job runs make bootstrap and make security', () => {
    const release = readWorkflow(RELEASE_WORKFLOW_PATH);
    const verifyJob = extractJobBlock(release, 'verify');
    const steps = extractSteps(verifyJob);

    const bootstrapIndex = steps.findIndex((step) => /run:\s*.*make bootstrap/.test(step));
    assert.notEqual(
        bootstrapIndex,
        -1,
        'release.yml verify job must run make bootstrap before security scans'
    );

    const securityIndex = steps.findIndex((step) => /run:\s*.*make security/.test(step));
    assert.notEqual(
        securityIndex,
        -1,
        'release.yml verify job must run make security to enforce continuous scanning'
    );

    assert.ok(
        bootstrapIndex < securityIndex,
        'release.yml verify job must run make bootstrap before make security'
    );
});
