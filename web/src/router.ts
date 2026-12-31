import type { Component } from 'vue';
import { createRouter, createWebHistory } from 'vue-router';
import type { RouteRecordRaw } from 'vue-router';

import useAuthentication from '~/compositions/useAuthentication';
import useConfig from '~/compositions/useConfig';
import useUserConfig from '~/compositions/useUserConfig';

declare module 'vue-router' {
  interface RouteMeta {
    authentication?: 'required' | 'guest-only';
    layout?: 'default' | 'blank';
    wide?: true; // 저장소 사이드바 없이 화면 전체를 쓴다
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    redirect: { name: 'repos' },
  },
  {
    path: '/repos',
    component: (): Component => import('~/views/RouterView.vue'),
    children: [
      {
        path: '',
        name: 'repos',
        component: (): Component => import('~/views/arc/HomeView.vue'),
        meta: { authentication: 'required' },
      },
      {
        path: 'add',
        name: 'repo-add',
        component: (): Component => import('~/views/RepoAdd.vue'),
        meta: { authentication: 'required' },
      },
      {
        path: ':repoId',
        component: (): Component => import('~/views/repo/RepoWrapper.vue'),
        props: true,
        children: [
          {
            path: '',
            name: 'repo',
            component: (): Component => import('~/views/arc/RunsView.vue'),
          },
          {
            path: 'new',
            name: 'repo-new-workflow',
            component: (): Component => import('~/views/arc/NewWorkflowView.vue'),
          },
          {
            path: 'insights',
            name: 'repo-insights',
            component: (): Component => import('~/views/arc/InsightsView.vue'),
          },
          {
            path: 'tests',
            name: 'repo-tests',
            component: (): Component => import('~/views/arc/TestsView.vue'),
          },
          {
            path: 'deployments',
            name: 'repo-deployments',
            component: (): Component => import('~/views/arc/DeploymentsView.vue'),
          },
          {
            path: 'artifacts',
            name: 'repo-artifacts',
            component: (): Component => import('~/views/arc/ArtifactsView.vue'),
          },
          {
            path: 'caches',
            name: 'repo-caches',
            component: (): Component => import('~/views/arc/CachesView.vue'),
          },
          {
            path: 'branches',
            name: 'repo-branches',
            component: (): Component => import('~/views/repo/RepoBranches.vue'),
          },
          {
            path: 'pull-requests',
            name: 'repo-pull-requests',
            component: (): Component => import('~/views/repo/RepoPullRequests.vue'),
          },
          // 예전 주소
          {
            path: 'branches/:branch',
            redirect: (to) => ({
              name: 'repo',
              params: { repoId: to.params.repoId },
              query: { branch: to.params.branch },
            }),
          },
          {
            path: 'pull-requests/:pr',
            redirect: (to) => ({ name: 'repo', params: { repoId: to.params.repoId }, query: { pr: to.params.pr } }),
          },
          {
            path: 'manual',
            name: 'repo-manual',
            redirect: (to) => ({ name: 'repo', params: { repoId: to.params.repoId }, query: { dispatch: '1' } }),
          },
          {
            path: 'pipeline/:pipelineId',
            component: (): Component => import('~/views/arc/RunView.vue'),
            props: true,
            meta: { wide: true },
            children: [
              {
                path: ':stepId?',
                name: 'repo-pipeline',
                component: (): Component => import('~/views/arc/RunPage.vue'),
                props: true,
              },
              {
                path: 'changed-files',
                name: 'repo-pipeline-changed-files',
                component: (): Component => import('~/views/repo/pipeline/PipelineChangedFiles.vue'),
              },
              {
                path: 'config',
                name: 'repo-pipeline-config',
                component: (): Component => import('~/views/repo/pipeline/PipelineConfig.vue'),
                props: true,
              },
              {
                path: 'errors',
                name: 'repo-pipeline-errors',
                component: (): Component => import('~/views/repo/pipeline/PipelineErrors.vue'),
                props: true,
              },
              {
                path: 'debug',
                name: 'repo-pipeline-debug',
                component: (): Component => import('~/views/repo/pipeline/PipelineDebug.vue'),
                props: true,
                meta: { authentication: 'required' },
              },
            ],
          },
          {
            path: 'settings',
            component: (): Component => import('~/views/repo/settings/RepoSettings.vue'),
            meta: { authentication: 'required' },
            props: true,
            children: [
              {
                path: '',
                name: 'repo-settings',
                component: (): Component => import('~/views/repo/settings/General.vue'),
                props: true,
              },
              {
                path: 'secrets',
                name: 'repo-settings-secrets',
                component: (): Component => import('~/views/repo/settings/Secrets.vue'),
                props: true,
              },
              {
                path: 'registries',
                name: 'repo-settings-registries',
                component: (): Component => import('~/views/repo/settings/Registries.vue'),
                props: true,
              },
              {
                path: 'crons',
                name: 'repo-settings-crons',
                component: (): Component => import('~/views/repo/settings/Crons.vue'),
                props: true,
              },
              {
                path: 'badge',
                name: 'repo-settings-badge',
                component: (): Component => import('~/views/repo/settings/Badge.vue'),
                props: true,
              },
              {
                path: 'actions',
                name: 'repo-settings-actions',
                component: (): Component => import('~/views/repo/settings/Actions.vue'),
                props: true,
              },
              {
                path: 'extensions',
                name: 'repo-settings-extensions',
                component: (): Component => import('~/views/repo/settings/Extensions.vue'),
                props: true,
              },
            ],
          },
        ],
      },
      {
        path: ':repoOwner/:repoName/:pathMatch(.*)*',
        component: (): Component => import('~/views/repo/RepoDeprecatedRedirect.vue'),
        props: true,
      },
    ],
  },
  {
    path: '/help',
    name: 'help',
    component: (): Component => import('~/views/arc/HelpView.vue'),
    meta: { authentication: 'required' },
  },
  {
    path: '/runners',
    name: 'runners',
    component: (): Component => import('~/views/arc/RunnersView.vue'),
    meta: { authentication: 'required' },
  },
  {
    path: '/orgs/:orgId',
    component: (): Component => import('~/views/org/OrgWrapper.vue'),
    props: true,
    children: [
      {
        path: '',
        name: 'org',
        component: (): Component => import('~/views/org/OrgRepos.vue'),
        props: true,
      },
      {
        path: 'settings',
        component: (): Component => import('~/views/org/settings/OrgSettingsWrapper.vue'),
        meta: { authentication: 'required' },
        props: true,
        children: [
          {
            path: '',
            name: 'org-settings',
            redirect: { name: 'org-settings-secrets' },
          },
          {
            path: 'secrets',
            name: 'org-settings-secrets',
            component: (): Component => import('~/views/org/settings/OrgSecrets.vue'),
            props: true,
          },
          {
            path: 'registries',
            name: 'org-settings-registries',
            component: (): Component => import('~/views/org/settings/OrgRegistries.vue'),
            props: true,
          },
          {
            path: 'agents',
            name: 'org-settings-agents',
            component: (): Component => import('~/views/org/settings/OrgAgents.vue'),
            props: true,
          },
        ],
      },
    ],
  },
  {
    path: '/org/:orgName/:pathMatch(.*)*',
    component: (): Component => import('~/views/org/OrgDeprecatedRedirect.vue'),
    props: true,
  },
  {
    path: '/admin',
    component: (): Component => import('~/views/admin/AdminSettingsWrapper.vue'),
    meta: { authentication: 'required' },
    children: [
      {
        path: '',
        name: 'admin-settings',
        component: (): Component => import('~/views/admin/AdminInfo.vue'),
      },
      {
        path: 'secrets',
        name: 'admin-settings-secrets',
        component: (): Component => import('~/views/admin/AdminSecrets.vue'),
      },
      {
        path: 'registries',
        name: 'admin-settings-registries',
        component: (): Component => import('~/views/admin/AdminRegistries.vue'),
      },
      {
        path: 'repos',
        name: 'admin-settings-repos',
        component: (): Component => import('~/views/admin/AdminRepos.vue'),
      },
      {
        path: 'users',
        name: 'admin-settings-users',
        component: (): Component => import('~/views/admin/AdminUsers.vue'),
      },
      {
        path: 'orgs',
        name: 'admin-settings-orgs',
        component: (): Component => import('~/views/admin/AdminOrgs.vue'),
      },
      {
        path: 'agents',
        name: 'admin-settings-agents',
        component: (): Component => import('~/views/admin/AdminAgents.vue'),
      },
      {
        path: 'queue',
        name: 'admin-settings-queue',
        component: (): Component => import('~/views/admin/AdminQueue.vue'),
      },
      {
        path: 'forges',
        component: (): Component => import('~/views/RouterView.vue'),
        props: true,
        children: [
          {
            path: '',
            name: 'admin-settings-forges',
            component: (): Component => import('~/views/admin/forges/AdminForges.vue'),
          },
          {
            path: ':forgeId',
            name: 'admin-settings-forge',
            component: (): Component => import('~/views/admin/forges/AdminForge.vue'),
            props: true,
          },
          {
            path: 'create',
            name: 'admin-settings-forge-create',
            component: (): Component => import('~/views/admin/forges/AdminForgeCreate.vue'),
          },
        ],
      },
    ],
  },

  {
    path: '/user',
    component: (): Component => import('~/views/user/UserWrapper.vue'),
    meta: { authentication: 'required' },
    children: [
      {
        path: '',
        name: 'user',
        component: (): Component => import('~/views/user/UserGeneral.vue'),
      },
      {
        path: 'secrets',
        name: 'user-secrets',
        component: (): Component => import('~/views/user/UserSecrets.vue'),
      },
      {
        path: 'registries',
        name: 'user-registries',
        component: (): Component => import('~/views/user/UserRegistries.vue'),
      },
      {
        path: 'cli-and-api',
        name: 'user-cli-and-api',
        component: (): Component => import('~/views/user/UserCLIAndAPI.vue'),
      },
      {
        path: 'agents',
        name: 'user-agents',
        component: (): Component => import('~/views/user/UserAgents.vue'),
      },
    ],
  },
  {
    path: '/login',
    name: 'login',
    component: (): Component => import('~/views/Login.vue'),
    meta: { layout: 'blank', authentication: 'guest-only' },
  },
  {
    path: '/cli/auth',
    component: (): Component => import('~/views/cli/Auth.vue'),
    meta: { authentication: 'required' },
  },

  // TODO: deprecated routes => remove after some time
  {
    path: '/:ownerOrOrgId',
    redirect: (route) => ({ name: 'org', params: route.params }),
  },
  {
    path: '/:repoOwner/:repoName/:pathMatch(.*)*',
    component: (): Component => import('~/views/repo/RepoDeprecatedRedirect.vue'),
    props: true,
  },

  // not found handler
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: (): Component => import('~/views/NotFound.vue'),
  },
];

const { rootPath } = useConfig();
const router = createRouter({
  history: createWebHistory(),
  // 안쪽 상자가 스크롤되므로 화면을 옮기면 직접 맨 위로 올린다
  scrollBehavior(to, from) {
    // 주소에 자리(#…)가 있으면 그 화면이 알아서 찾아간다
    if (to.path !== from.path && !to.hash) {
      document.getElementById('scroll-component')?.scrollTo({ top: 0 });
    }
    return false;
  },
  routes: routes.map((r) => ({ ...r, path: `${rootPath}${r.path}` })),
});

router.beforeEach(async (to, _, next) => {
  const authenticationMode = to.matched.toReversed().find((record) => record.meta.authentication != null)
    ?.meta.authentication;

  const config = useUserConfig();
  const { redirectUrl } = config.userConfig.value;

  const { isAuthenticated } = useAuthentication();

  // redirect to saved url when not on login page
  if (redirectUrl !== '' && isAuthenticated && authenticationMode !== 'guest-only') {
    config.setUserConfig('redirectUrl', '');
    next(redirectUrl);
    return;
  }

  if (authenticationMode === 'required' && !isAuthenticated) {
    config.setUserConfig('redirectUrl', to.fullPath);
    next({ name: 'login' });
    return;
  }

  if (authenticationMode === 'guest-only' && isAuthenticated) {
    next({ name: 'home' });
    return;
  }

  next();
});

export default router;
