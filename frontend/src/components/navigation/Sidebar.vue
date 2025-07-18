<template>
    <aside class="h-full w-64 bg-slate-100 dark:bg-slate-800 p-4 flex flex-col justify-between">
        <ul>
            <li
                v-for="p in pages"
                :key="p.name"
                @click="navigate(p.path)"
                class="flex items-center gap-2 px-4 py-2 rounded cursor-pointer transition-colors duration-200"
                :class="{
                'bg-blue-800 text-white': route.path === p.path,
                'text-gray-700 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-700':
                    route.path !== p.path,
                }"
            >
                <component :is="p.icon" class="w-5 h-5" />
                {{ p.label }}
            </li>
        </ul>
        <div class="flex justify-center items-center">
            <!-- toggle dark/light -->
            <Button variant="secondary" @click="toggleDark">
                <SunIcon v-if="isDark" class="w-5 h-5" />
                <MoonIcon v-else class="w-5 h-5" />
            </Button>
        </div>
    </aside>
</template>

<script lang="ts">
import { defineComponent, ref, watch, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { pages } from '@/config/pages';
import Button from '@/components/ui/Button.vue';
import { SunIcon, MoonIcon } from 'lucide-vue-next';

export default defineComponent({
    name: 'Sidebar',
    components: { Button, SunIcon, MoonIcon },
    setup() {
        const router = useRouter();
        const route = useRoute();

        const navigate = (path: string) => {
            if (router.currentRoute.value.path !== path) {
                router.push(path);
            }
        };

        // dark mode simple
        const isDark = ref(true);
        onMounted(() => {
            const saved = localStorage.getItem('theme');
            isDark.value = saved !== 'light';
            document.documentElement.classList.toggle('dark', isDark.value);
        });
        watch(isDark, (v) => {
            document.documentElement.classList.toggle('dark', v);
            localStorage.setItem('theme', v ? 'dark' : 'light');
        });
        const toggleDark = () => (isDark.value = !isDark.value);

        return { pages, route, navigate, isDark, toggleDark };
    },
});
</script>
