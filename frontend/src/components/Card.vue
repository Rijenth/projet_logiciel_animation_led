<!-- src/components/Card.vue -->
<template>
    <div :class="cardClasses" v-bind="attrs">
        <!-- Named slot “header” (e.g. title, custom header content) -->
        <div v-if="$slots.header" class="mb-4">
            <slot name="header" />
        </div>

        <!-- Named slot “image” for top media -->
        <div v-if="$slots.image" class="mb-4">
            <slot name="image" />
        </div>

        <!-- Default slot for arbitrary content -->
        <div class="flex-1">
            <slot />
        </div>

        <!-- Named slot “footer” (e.g. buttons, links) -->
        <div v-if="$slots.footer" class="mt-4">
            <slot name="footer" />
        </div>
    </div>
</template>

<script lang="ts">
import { defineComponent, computed, useAttrs } from 'vue';

export default defineComponent({
    name: 'Card',
    inheritAttrs: false,
    props: {
        /** Tailwind padding classes */
        padding: { type: String, default: 'p-4' },
        /** Background color classes */
        bg: { type: String, default: 'bg-white dark:bg-gray-800' },
        /** Show border? */
        bordered: { type: Boolean, default: true },
        /** Border color classes */
        borderColor: { type: String, default: 'border-gray-200 dark:border-gray-700' },
        /** Rounded corners? */
        rounded: { type: Boolean, default: true },
        /** Rounded corner class */
        roundedClass: { type: String, default: 'rounded-lg' },
        /** Drop shadow? */
        shadow: { type: Boolean, default: true },
        /** Shadow class */
        shadowClass: { type: String, default: 'shadow-md' },
        /** Add extra custom classes */
        extraClass: { type: String, default: '' },
    },
    setup(props) {
        const attrs = useAttrs();
        const cardClasses = computed(() => {
            const classes = [
                props.bg,
                props.padding,
                props.bordered ? `border ${props.borderColor}` : '',
                props.rounded ? props.roundedClass : '',
                props.shadow ? props.shadowClass : '',
                props.extraClass,
                (attrs.class as string) || '',
            ];
            return classes.filter(Boolean).join(' ');
        });
        return { attrs, cardClasses };
    },
});
</script>
