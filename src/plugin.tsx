import {
  createPlugin,
  createRoutableExtension,
} from '@backstage/core-plugin-api';
import { createRouteRef } from '@backstage/core-plugin-api';

export const requestPortalPlugin = createPlugin({
  id: 'request-portal',
  routes: {
    root: createRouteRef({
      id: 'request-portal',
    }),
  },
});

export const RequestPortalPage = requestPortalPlugin.provide(
  createRoutableExtension({
    name: 'RequestPortalPage',
    component: () => import('./components/RequestPortalPage').then(m => m.RequestPortalPage),
    mountPoint: requestPortalPlugin.routes.root,
  }),
);
