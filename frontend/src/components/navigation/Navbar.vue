<template>
    <nav
        class="flex items-center justify-between px-4 py-2 bg-slate-100 dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700"
    >
        <div class="flex items-center gap-8">

            <!-- Logo on the left -->
            <div class="flex items-center gap-4">
                <img src="@/assets/images/logo-luminax.png" alt="App Logo" class="h-12 w-auto" />
                <h2 class="text-xl font-semibold uppercase text-gradient">Luminax</h2>
            </div>
            
        </div>
    </nav>
</template>

<script lang="ts">
import { defineComponent } from 'vue';

export default defineComponent({
    components: {},
    setup() {},
});
</script>
