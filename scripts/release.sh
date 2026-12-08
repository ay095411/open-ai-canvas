#!/usr/bin/env bash

# 一条命令发版：改 VERSION、把 CHANGELOG 的 ## Unreleased 落成版本段、提交、打标签、推送。
#
# 用法：scripts/release.sh v1.9.4
#
# 为什么必须打标签：只有推送 v* 标签才会触发 .github/workflows/publish-images.yml，
# 产出 GHCR 的版本镜像和 GitHub Release —— 后台「系统在线更新」读的就是这两样。
# 推普通分支不会发版，也不会影响线上。
#
# 前置：先在 CHANGELOG.md 的 ## Unreleased 下写清这次改了什么，工作区保持干净。

set -Eeuo pipefail

BRANCH="${RELEASE_BRANCH:-ui-redesign}"
REMOTE="${RELEASE_REMOTE:-origin}"

fail() {
    printf '发版失败：%s\n' "$1" >&2
    exit 1
}

[[ $# -eq 1 ]] || fail "用法：scripts/release.sh v1.9.4"

version="$1"
[[ "$version" == v* ]] || version="v$version"
# 与 .github/scripts/promote-image.sh 的版本标签规则保持一致。
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?([.-][0-9A-Za-z.-]+)?$ ]] ||
    fail "版本号必须是 vX.Y.Z 形式，例如 v1.9.4"

cd "$(dirname "$0")/.."
[[ -f VERSION && -f CHANGELOG.md ]] || fail "请在仓库根目录运行"
[[ -z "$(git status --porcelain)" ]] || fail "工作区有未提交的改动，先提交或 stash"
[[ "$(git rev-parse --abbrev-ref HEAD)" == "$BRANCH" ]] || fail "当前不在 $BRANCH 分支（可用 RELEASE_BRANCH 覆盖）"
git rev-parse -q --verify "refs/tags/$version" >/dev/null && fail "本地已存在标签 $version"
if git ls-remote --tags --exit-code "$REMOTE" "refs/tags/$version" >/dev/null 2>&1; then
    fail "远端已存在标签 $version（版本号已被占用，换一个）"
fi

# 取 ## Unreleased 与下一个 ## 之间的正文；空着说明这次没写更新内容。
# 正文通过环境变量传给 awk：Git Bash 下 mktemp 的路径是 /tmp/...，原生 awk 会把它
# 转成带反斜杠的 Windows 路径，-v 赋值时反斜杠会被当转义吃掉（\Users → Users），
# 结果读不到文件、正文静默丢失。环境变量不做转义处理。
body="$(awk '
    /^## Unreleased[[:space:]]*$/ { inside = 1; next }
    inside && /^## / { exit }
    inside { print }
' CHANGELOG.md | sed -e '/./,$!d')"
[[ -n "$(printf '%s' "$body" | tr -d '[:space:]')" ]] || fail "CHANGELOG.md 的 ## Unreleased 下还没有内容，先写这次改了什么"

printf '%s\n' "$version" > VERSION

# 把 Unreleased 的正文搬到新版本段下面，Unreleased 留空给下次。
BODY="$body" HEADING="## $version" awk '
    /^## Unreleased[[:space:]]*$/ {
        print "## Unreleased"
        print ""
        print ENVIRON["HEADING"]
        print ""
        print ENVIRON["BODY"]
        print ""
        skip = 1
        next
    }
    skip && /^## / { skip = 0 }
    skip { next }
    { print }
' CHANGELOG.md > CHANGELOG.md.next
mv CHANGELOG.md.next CHANGELOG.md

git add VERSION CHANGELOG.md
git commit -q -m "chore(release): $version"
git tag -a "$version" -m "$version"
printf '已提交并打好本地标签 %s，开始推送…\n' "$version"

if ! git push "$REMOTE" "HEAD:refs/heads/$BRANCH" || ! git push "$REMOTE" "refs/tags/$version"; then
    fail "推送失败。本地提交和标签都已就绪，网络恢复后重跑：
  git push $REMOTE HEAD:refs/heads/$BRANCH && git push $REMOTE refs/tags/$version"
fi

repo="$(git remote get-url "$REMOTE" | sed -E 's#.*github\.com[:/](.+)$#\1#; s#\.git$##')"
printf '\n发版已触发：https://github.com/%s/actions/workflows/publish-images.yml\n' "$repo"
printf '约 15 分钟后流水线转绿，再到后台「系统设置 → 系统更新」点更新。\n'
printf '如果检查失败，这一次不会产出 Release，修好后换一个版本号重跑本脚本。\n'
