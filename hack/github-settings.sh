#!/usr/bin/env bash
# github-settings applies the repository settings that CI relies on but that
# live outside the repo: merge methods, the "main" ruleset (required PR,
# linear history, squash only, required status checks), and the security
# features (secret scanning, push protection, Dependabot alerts and security
# updates, CodeQL default setup) and GitHub Pages for the website. It is idempotent: run it whenever a required
# check is renamed or a new gate is added, so the settings stay reviewable here
# instead of drifting in the GitHub UI.
#
# It also lets GitHub Actions create pull requests, which release-please needs.
#
# Secret scanning, CodeQL, Pages, and private vulnerability reporting are not
# available on a private repository on a free plan; those steps are skipped
# with a note there.
#
# Requires `gh` authenticated as a repository admin.
#
# Usage:
#   hack/github-settings.sh            # apply
#   DRY_RUN=1 hack/github-settings.sh  # print what would be sent
set -euo pipefail

repo="${GH_REPO:-bmorton/smobotctl}"
ruleset_name="main"
dry_run="${DRY_RUN:-0}"

# Required status checks: the job *names* (not ids) of the gates every PR to
# main must pass. Workflows gated by trigger `paths:` filters (zizmor) never
# report on unrelated PRs and must not be listed here.
required_checks=(
  "Lint"         # ci.yml
  "Test"         # ci.yml
  "Build"        # ci.yml
  "govulncheck"  # ci.yml
  "DCO check"    # dco.yml
  "PR title"     # pr-title.yml
)
github_actions_app_id=15368

api() {
  local method="$1" path="$2"
  shift 2
  if [ "$dry_run" = "1" ]; then
    echo "DRY RUN: gh api -X $method $path $*" >&2
    if [ -n "${body:-}" ]; then echo "$body" | jq . >&2; fi
    return 0
  fi
  if [ -n "${body:-}" ]; then
    gh api -X "$method" "$path" "$@" --input - <<<"$body"
  else
    gh api -X "$method" "$path" "$@"
  fi
}

echo "== Merge methods"
body='{
  "allow_merge_commit": false,
  "allow_rebase_merge": false,
  "allow_squash_merge": true,
  "allow_auto_merge": true,
  "delete_branch_on_merge": true,
  "squash_merge_commit_title": "PR_TITLE",
  "squash_merge_commit_message": "PR_BODY"
}'
api PATCH "repos/$repo" --jq '{allow_merge_commit,allow_rebase_merge,allow_auto_merge,squash_merge_commit_title,squash_merge_commit_message}'

echo "== Actions may create pull requests (release-please)"
body='{"default_workflow_permissions":"read","can_approve_pull_request_reviews":true}'
api PUT "repos/$repo/actions/permissions/workflow" && echo "workflow permissions: read-only token, may create PRs"

echo "== Dependabot alerts and security updates"
body=
api PUT "repos/$repo/vulnerability-alerts" && echo "vulnerability alerts: enabled"
api PUT "repos/$repo/automated-security-fixes" && echo "dependabot security updates: enabled"

echo "== Secret scanning and push protection"
body='{
  "security_and_analysis": {
    "secret_scanning": {"status": "enabled"},
    "secret_scanning_push_protection": {"status": "enabled"}
  }
}'
api PATCH "repos/$repo" --jq '{secret_scanning:.security_and_analysis.secret_scanning.status,push_protection:.security_and_analysis.secret_scanning_push_protection.status}' ||
  echo "skipped: not available on this repository (private without Advanced Security?)"

echo "== CodeQL default setup"
body='{"state":"configured","query_suite":"default","languages":["go","actions"]}'
# Returns 409 when it is already configured identically; that's fine.
if api PATCH "repos/$repo/code-scanning/default-setup" >/dev/null 2>&1; then
  body=
  api GET "repos/$repo/code-scanning/default-setup" --jq '{state,languages}'
else
  echo "skipped: not available on this repository (private without Advanced Security?)"
fi

echo "== GitHub Pages (the website, built by site.yml)"
# The custom domain also needs a DNS CNAME record from it to
# bmorton.github.io. Creating the site does not take the domain, so it is
# set afterwards; HTTPS can only be enforced once GitHub has issued the
# domain's certificate, which takes a few minutes the first time.
site_domain="smobotctl.bmorton.dev"
body='{"build_type":"workflow"}'
api POST "repos/$repo/pages" >/dev/null 2>&1 || true # 409 when it exists
body="$(jq -n --arg cname "$site_domain" '{build_type: "workflow", cname: $cname}')"
if api PUT "repos/$repo/pages"; then
  body='{"https_enforced":true}'
  api PUT "repos/$repo/pages" >/dev/null 2>&1 || echo "https not enforced yet: no certificate; run this again later"
  body=
  api GET "repos/$repo/pages" --jq '{cname,build_type,https_enforced}'
  body="$(jq -n --arg url "https://$site_domain" '{homepage: $url}')"
  api PATCH "repos/$repo" --jq '{homepage}'
else
  echo "skipped: not available on this repository (private?)"
fi

echo "== Private vulnerability reporting"
body=
api PUT "repos/$repo/private-vulnerability-reporting" && echo "private vulnerability reporting: enabled" ||
  echo "skipped: not available on this repository (private?)"

echo "== Ruleset: $ruleset_name"
checks_json="$(printf '%s\n' "${required_checks[@]}" |
  jq -R --argjson app "$github_actions_app_id" '{context: ., integration_id: $app}' | jq -s .)"
body="$(jq -n --arg name "$ruleset_name" --argjson checks "$checks_json" '{
  name: $name,
  target: "branch",
  enforcement: "active",
  bypass_actors: [
    {actor_id: 5, actor_type: "RepositoryRole", bypass_mode: "always"}
  ],
  conditions: {ref_name: {include: ["~DEFAULT_BRANCH"], exclude: []}},
  rules: [
    {type: "deletion"},
    {type: "non_fast_forward"},
    {type: "required_linear_history"},
    {type: "pull_request", parameters: {
      required_approving_review_count: 0,
      dismiss_stale_reviews_on_push: false,
      require_code_owner_review: false,
      require_last_push_approval: false,
      required_review_thread_resolution: false,
      allowed_merge_methods: ["squash"]
    }},
    {type: "required_status_checks", parameters: {
      strict_required_status_checks_policy: false,
      do_not_enforce_on_create: false,
      required_status_checks: $checks
    }}
  ]
}')"
existing_id="$(gh api "repos/$repo/rulesets" --jq ".[] | select(.name == \"$ruleset_name\") | .id" | head -n1)"
if [ -n "$existing_id" ]; then
  api PUT "repos/$repo/rulesets/$existing_id" --jq '{id,name,enforcement,rules:[.rules[].type]}'
else
  api POST "repos/$repo/rulesets" --jq '{id,name,enforcement,rules:[.rules[].type]}'
fi

if [ "$dry_run" != "1" ]; then
  echo "== Required checks now:"
  gh api "repos/$repo/rulesets" --jq ".[] | select(.name == \"$ruleset_name\") | .id" | head -n1 |
    xargs -I{} gh api "repos/$repo/rulesets/{}" \
      --jq '.rules[] | select(.type=="required_status_checks") | .parameters.required_status_checks[].context'
fi

# Not applied here on purpose:
#   actions/permissions sha_pinning_required=true would also apply to the
#   reusable SLSA generator workflow, which must be referenced by tag
#   (see release.yml), and would break releases.
