import { createRouter, createWebHashHistory, RouteRecordRaw } from 'vue-router';
import { pages } from '@/config/pages';

const routes: RouteRecordRaw[] = pages.map((p) => ({
    path: p.path,
    name: p.name,
    component: () => import(`../pages/${p.name}.vue`), // lazy load
    meta: { label: p.label, description: p.description },
}));

const router = createRouter({
    history: createWebHashHistory(),
    routes,
    scrollBehavior: () => ({ left: 0, top: 0 }),
});

export default router;
