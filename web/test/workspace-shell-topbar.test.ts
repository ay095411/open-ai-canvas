import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { zhCN } from "../src/i18n/messages/zh-CN";

const layout = (name: string) => resolve(import.meta.dir, `../src/components/layout/${name}`);
const read = (name: string) => readFileSync(layout(name), "utf8");

describe("responsive workspace shell", () => {
    test("persists desktop collapse independently of the mobile drawer", () => {
        const shell = read("app-top-nav.tsx");
        expect(shell).toContain("useState(readWorkspaceSidebarCollapsed)");
        expect(shell).toContain("writeWorkspaceSidebarCollapsed(next)");
        expect(shell).toContain("setMobileSidebarExpanded((current) => !current)");
        expect(shell).toContain("if (isMobileViewport) setMobileSidebarExpanded(false)");
        expect(shell).toContain('aria-label={t("shell.collapseSidebar")} onClick={() => setMobileSidebarExpanded(false)}');
        expect(zhCN.shell.collapseSidebar).toBe("收起侧栏");
    });

    test("mobile drawer never inherits the desktop collapsed label or width", () => {
        const shell = read("app-top-nav.tsx");
        expect(shell).toContain("const sidebarCollapsed = !isMobileViewport && desktopSidebarCollapsed");
        expect(shell).toContain("collapsed={sidebarCollapsed}");
        expect(shell).toContain('sidebarCollapsed && "is-collapsed"');
        expect(shell).toContain('media.addEventListener("change", updateViewport)');
        expect(shell).toContain('media.removeEventListener("change", updateViewport)');
        expect(shell).toContain("onCollapse={isMobileViewport ? () => setMobileSidebarExpanded(false) : collapseDesktopSidebar}");
        const css = readFileSync(resolve(import.meta.dir, "../src/styles/workspace-product.css"), "utf8");
        expect(css).toMatch(/\.app-workspace-nav-link\.is-collapsed \.app-workspace-nav-title\s*\{[^}]*white-space:\s*normal;[^}]*text-overflow:\s*clip;/s);
    });

    test("shell keeps navigation and overlay hosts mounted with the page stage", () => {
        const shell = read("app-top-nav.tsx");

        expect(shell).toContain("<WorkspaceTopBar sidebarOpen=");
        expect(shell).toContain("<WorkspaceSidebarNav");
        expect(shell).toContain("onNavigate={handleNavClick}");
        expect(shell).toContain("<WorkspaceTopBarExtensionProvider>");
        expect(shell).toContain("<WorkspaceAuthHost />");
        expect(shell).toContain("<WorkspaceWalletHost />");
        expect(shell).toContain("<WorkspaceSettingsHost />");
        expect(shell).toContain("<WorkspaceStorageLimitNotice />");
        expect(shell.indexOf("<WorkspaceAuthHost />")).toBeGreaterThan(shell.indexOf("</WorkspaceTopBarExtensionProvider>"));
    });

    test("topbar exposes the mobile sidebar control, extension and actions", () => {
        const topbar = read("workspace-top-bar.tsx");

        expect(topbar).toContain('aria-label={sidebarOpen ? "收起侧栏" : "展开侧栏"}');
        expect(topbar).toContain("onClick={onToggleSidebar}");
        expect(topbar).toContain("<WorkspaceTopBarExtensionSlot />");
        expect(topbar).toContain("<WorkspaceTopBarActions />");
        expect(read("workspace-sidebar-nav.tsx")).toContain('className="app-workspace-sidebar-brand-button group"');
    });

    test("sidebar account area keeps checkin and both public and signed-in announcements reachable", () => {
        const sidebar = read("workspace-sidebar-nav.tsx");
        const actions = read("workspace-topbar-actions.tsx");

        expect(sidebar).toContain("<WorkspaceSidebarCheckin collapsed={collapsed} />");
        expect(sidebar).toContain('<SystemAnnouncementCenter className="app-workspace-sidebar-notification" />');
        expect(sidebar).toContain('<SystemAnnouncementCenter userId={user.id} className="app-workspace-sidebar-notification" autoOpen />');
        expect(actions).toContain("creditsEnabled && Boolean(user)");
        expect(actions).toContain("onClick={() => (teamsEnabled ? openSpaceDirectory() : openWorkspaceWallet())}");
        expect(actions).toContain("<AnimatedThemeToggler");
    });

    test("team spaces keep local chrome while using scoped balances and navigation", () => {
        const sidebar = read("workspace-sidebar-nav.tsx");
        const actions = read("workspace-topbar-actions.tsx");
        expect(sidebar).toContain("<TeamSpaceSwitcher collapsed={collapsed} onNavigate={onNavigate} />");
        expect(sidebar).toContain('toolItem("assets", `${base}/assets`)');
        expect(sidebar).toContain("!teamId ? <WorkspaceCreationRecords");
        expect(sidebar).toContain("!teamId ? <WorkspaceSidebarCheckin");
        expect(actions).toContain("creditsEnabled && Boolean(user) && !teamsEnabled");
        expect(actions).toContain("data?.spaces.find((space) => space.teamId === teamId) : data?.personal");
        expect(actions).toContain("<TeamInvitationTrigger userId={user.id} />");
        expect(actions).toContain("<WorkspaceTopBarQQGroup />");
        const userLayout = readFileSync(resolve(import.meta.dir, "../src/layouts/user-layout.tsx"), "utf8");
        expect(userLayout).not.toContain('document.addEventListener("visibilitychange"');
        expect(readFileSync(resolve(import.meta.dir, "../src/components/auth/auth-session-hydrator.tsx"), "utf8")).toContain("useFeatureAvailabilitySync();");
    });

    test("guest sidebar login retains an accessible entry in both widths", () => {
        const sidebar = read("workspace-sidebar-nav.tsx");
        const css = readFileSync(resolve(import.meta.dir, "../src/styles/globals.css"), "utf8");

        expect(sidebar).toContain('to="/login" onClick={(event) => interceptAuthLink(event)}');
        expect(sidebar).toContain('aria-label="登录/注册" title="登录/注册"');
        expect(sidebar).toMatch(/className="app-workspace-sidebar-profile-avatar">\s*<CoalAvatar/);
        expect(sidebar).toMatch(/!collapsed\s*\?\s*\(?\s*<span className="app-workspace-sidebar-profile-copy"/);
        expect(css).toContain(".app-workspace-sidebar-profile");
    });
});
