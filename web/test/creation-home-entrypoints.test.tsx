import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { renderToStaticMarkup } from "react-dom/server";
import { MemoryRouter } from "react-router";
import { CreationHomeAgentEntry } from "../src/pages/create/creation-home-feature-matrix";

function renderEntry(openingAgentCanvas = false) {
    return renderToStaticMarkup(
        <MemoryRouter>
            <CreationHomeAgentEntry onOpenAgentNewCanvas={() => {}} onOpenHistory={() => {}} openingAgentCanvas={openingAgentCanvas} />
        </MemoryRouter>,
    );
}

test("home retains Agent collaboration without creation chooser or resource tools", () => {
    const html = renderEntry();
    expect(html).toContain("需要一起梳理素材和镜头？");
    expect(html).toContain("新建画布，与 Agent 创作");
    expect(html).toContain('href="/canvas?agent=1"');
    expect(html).toContain("历史对话");
    for (const removed of ["选择创作方式", "资源与工具", 'href="/toolbox/image"', 'href="/projects"', 'href="/assets"', 'href="/skills"', 'href="/plugins"', "<video", "<img"]) expect(html).not.toContain(removed);
    const page = readFileSync(new URL("../src/pages/create/index.tsx", import.meta.url), "utf8");
    expect(page).toContain("<CreationHomeAgentEntry");
    const emptyStart = page.indexOf("{isEmpty ? (");
    const threadStart = page.indexOf('<div className="creation-thread-workbench">', emptyStart);
    expect(emptyStart).toBeGreaterThanOrEqual(0);
    expect(threadStart).toBeGreaterThan(emptyStart);
    const emptyHome = page.slice(emptyStart, threadStart);
    expect(emptyHome).toContain("{!workspaceTeamId && <CreationHomeAgentEntry");
    expect(emptyHome).toContain("{!workspaceTeamId && <CreationShowcaseBand");
    expect(emptyHome).toContain("{workspaceTeamId && <CreationRecentProjects />}");
    expect(emptyHome.match(/<CreationRecentProjects\b/g)).toHaveLength(1);
    expect(emptyHome).not.toContain('className="creation-recent-canvases');
    const sidebar = readFileSync(new URL("../src/components/layout/workspace-sidebar-nav.tsx", import.meta.url), "utf8");
    const recordsIndex = sidebar.indexOf("<WorkspaceCreationRecords");
    expect(recordsIndex).toBeGreaterThan(sidebar.indexOf("{groups.map"));
    expect(recordsIndex).toBeLessThan(sidebar.indexOf("</LayoutGroup>"));
    expect(recordsIndex).toBeLessThan(sidebar.indexOf("<WorkspaceSidebarProfile collapsed={collapsed} user={user}"));
    expect(sidebar).toContain("<WorkspaceCreationRecords collapsed={collapsed} onExpand={onExpand} onNavigate={onNavigate}");
    expect(page).toContain("<CreationShowcaseBand onStartPrompt={startPrompt}");
    expect(page).not.toContain('aria-label="查看历史对话"');
    expect(page).toContain("onOpenHistory={() => setHistoryOpen(true)}");
    expect(page).toContain("<CreationHistoryDrawer");
    expect(page).not.toContain("CreationHomeEntrypoints");
    expect(page).not.toContain("CreationHomeTools");
});

test("home content band stays independent of composer width", () => {
    const css = readFileSync(new URL("../src/pages/create/creation-home-feature-matrix.css", import.meta.url), "utf8");
    const globalCss = readFileSync(new URL("../src/styles/globals.css", import.meta.url), "utf8");
    const dashboard = css.split(".creation-home-dashboard {")[1].split("}")[0];
    expect(dashboard).toContain("width: 100%;");
    expect(dashboard).not.toContain("--creation-stage-max-width");
    const viewport = globalCss.match(/\.app-user-workspace \.creation-home > \.creation-empty-workspace\s*\{([^}]+)\}/)?.[1];
    expect(viewport).toContain("max(var(--space-5), calc((100% - 1440px) / 2))");
    expect(globalCss).toContain("--creation-stage-max-width: 960px;");
    expect(globalCss).toContain("width: min(100%, var(--creation-stage-max-width));");
    const collaboration = css.split(".creation-home-agent-entry {")[1].split("}")[0];
    expect(collaboration).toContain("width: min(100%, var(--creation-stage-max-width));");
    expect(collaboration).toContain("margin-inline: auto;");
    expect(css).not.toContain(".creation-home-entry-grid");
    expect(css).not.toContain(".creation-home-tools");
});

test("home uses a static dot grid in light mode while retaining the dark background", () => {
    const css = readFileSync(new URL("../src/styles/globals.css", import.meta.url), "utf8");
    // 日间点阵底可能有多条同色规则（其中一条带 .app-user-workspace 前缀，用于压过上游 frosted 段的 !important），
    // 所以按「含 data URI 的日间 .creation-home 规则」整体取，而不是拆单条选择器。
    const lightDotGridRules = [...css.matchAll(/html:not\(\.dark\)[^{}]*\.creation-home[^{}]*\{([^}]+)\}/g)]
        .map((match) => match[1])
        .filter((rule) => rule.includes("data:image/svg+xml"));
    expect(lightDotGridRules.length).toBeGreaterThan(0);
    for (const rule of lightDotGridRules) {
        expect(rule).toContain("#f8f8fa");
        expect(rule).toContain("%3Crect");
    }
    expect(css).toMatch(/html:not\(\.dark\) \.home-background\s*\{\s*display:\s*none;/);
    const shared = css.match(/\.app-user-workspace \.creation-home \{\s*--creation-stage-max-width:[^}]+\}/)?.[0];
    expect(shared).toContain("background-color: transparent !important;");
    expect(shared).toContain("background-image: none !important;");
});

test("explicit Agent canvas creation exposes pending state", () => {
    const html = renderEntry(true);
    expect(html).toContain("正在新建画布…");
    expect(html).toContain('disabled=""');
});
