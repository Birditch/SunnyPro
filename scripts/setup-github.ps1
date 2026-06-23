# Sets up the GitHub repo + governance for SunnyPro (run once, requires `gh auth login`).
#   pwsh ./scripts/setup-github.ps1 -Repo Birditch/SunnyPro -Visibility public
param(
  [string]$Repo = "Birditch/SunnyPro",
  [ValidateSet("public", "private")][string]$Visibility = "public"
)
$ErrorActionPreference = "Stop"
Write-Host "Setting up $Repo ($Visibility)..." -ForegroundColor Cyan

# 1) Use 'main' as the default branch.
git branch -M main

# 2) Create the GitHub repo from this directory and push.
gh repo create $Repo "--$Visibility" --source=. --remote=origin --push

# 3) Repo features: issues on, discussions on, wiki off, squash-merge, auto-delete branches.
gh repo edit $Repo --enable-issues --enable-discussions --enable-wiki=false `
  --enable-squash-merge --delete-branch-on-merge

# 4) Branch protection on `main`: require PR + 1 review + green CI, block force-push/delete.
$protection = @{
  required_status_checks        = @{
    strict   = $true
    contexts = @("Go (build · vet · smoke)", "Frontend (tsc · vite build)")
  }
  enforce_admins                = $false
  required_pull_request_reviews = @{
    required_approving_review_count = 1
    dismiss_stale_reviews           = $true
  }
  restrictions                     = $null
  required_conversation_resolution = $true
  allow_force_pushes               = $false
  allow_deletions                  = $false
} | ConvertTo-Json -Depth 8

$protection | gh api -X PUT "repos/$Repo/branches/main/protection" `
  -H "Accept: application/vnd.github+json" --input -

Write-Host "Done. Releases: push a tag (vX.Y.Z) for a stable release; pushes to main publish a rolling 'nightly' pre-release." -ForegroundColor Green
