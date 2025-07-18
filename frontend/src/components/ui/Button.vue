<template>
    <button :type="type" :class="buttonClasses" :disabled="disabled" @click="onClick">
        <slot>{{ label }}</slot>
    </button>
</template>

<script lang="ts">
import { defineComponent, computed } from 'vue';

export default defineComponent({
    name: 'Button',
    props: {
        label: { type: String, default: '' },
        disabled: { type: Boolean, default: false },
        type: {
            type: String as () => 'button' | 'submit' | 'reset',
            default: 'button',
        },
        variant: {
            type: String as () => 'primary' | 'secondary' | 'danger',
            default: 'primary',
        },
    },
    emits: ['click'],
    setup(props, { emit }) {
        const onClick = (e: MouseEvent) => {
            if (!props.disabled) {
                emit('click', e);
            }
        };

        const buttonClasses = computed(() => {
            const base =
                'px-4 py-2 font-semibold rounded-md focus:outline-none focus:ring-2 focus:ring-offset-2';
            let variantClasses = '';
            switch (props.variant) {
                case 'primary':
                    variantClasses =
                        'bg-blue-500 text-white hover:bg-blue-600 focus:ring-blue-400 ' +
                        'dark:bg-blue-400 dark:hover:bg-blue-500 dark:focus:ring-blue-300';
                    break;
                case 'secondary':
                    variantClasses =
                        'bg-slate-200 text-slate-800 hover:bg-slate-300 focus:ring-slate-400 ' +
                        'dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600 dark:focus:ring-slate-500';
                    break;
                case 'danger':
                    variantClasses =
                        'bg-red-500 text-white hover:bg-red-600 focus:ring-red-400 ' +
                        'dark:bg-red-600 dark:hover:bg-red-700 dark:focus:ring-red-500';
            }
            const disabledClasses = props.disabled ? 'opacity-50 cursor-not-allowed' : '';
            return [base, variantClasses, disabledClasses].join(' ');
        });

        return { onClick, buttonClasses };
    },
});
</script>
