import type { Stock } from "@/api/types";
import type { ColumnDef } from "@tanstack/vue-table";
import { h } from "vue";
import { ArrowUpIcon, ArrowDownIcon } from "lucide-vue-next";
import { Badge } from "@/components/ui/badge";

export const columns: ColumnDef<Stock>[] = [
    {
        accessorKey: 'ticker',
        header: () => h('div', { class: 'text-left' }, 'Ticker'),
        cell: ({ row }) => h(Badge, { variant: 'secondary', class: 'font-bold' }, () => row.original.ticker),
    },
    {
        accessorKey: 'company',
        header: () => h('div', { class: 'text-left' }, 'Company'),
        cell: ({ row }) => h('div', { class: 'text-left' }, row.original.company),
    },
    {
        accessorKey: 'target_price_from',
        header: () => h('div', { class: 'text-left' }, 'Target Price From'),
        cell: ({ row }) => {
            const formatted = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(row.original.target_price_from);
            return h('div', { class: 'text-rigth font-semibold' }, formatted);
        }
    },
    {
        accessorKey: 'target_price_to',
        header: () => h('div', { class: 'text-left' }, 'Target Price To'),
        cell: ({ row }) => {
            const formatted = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(row.original.target_price_to);
            const { target_price_from, target_price_to } = row.original;
            
            let colorClass = '';
            let icon = null;
            
            if (target_price_to < target_price_from) {
                colorClass = 'text-red-700';
                icon = h(ArrowDownIcon, { class: 'w-4 h-4 inline-block' });
            } else if (target_price_to > target_price_from) {
                colorClass = 'text-green-700';
                icon = h(ArrowUpIcon, { class: 'w-4 h-4 inline-block' });
            }
            
            return h('div', { class: `text-rigth font-semibold ${colorClass} flex items-center gap-1` }, [
                icon,
                formatted
            ]);
        }
    },
    {
        accessorKey: 'action',
        header: () => h('div', { class: 'text-left' }, 'Actual Rating Action'),
        cell: ({ row }) => {
            const { action } = row.original;
            return h(Badge, { variant: 'outline', class: `text-left font-semibold flex items-center gap-1` }, [
                action
            ]);
        },
    },
    {
        accessorKey: 'time',
        header: () => h('div', { class: 'text-left' }, 'Time'),
        cell: ({ row }) => {
            const date = new Date(row.original.time);
            const day = date.getDate();
            const month = date.toLocaleString('es-ES', { month: 'short' });
            const time = date.toLocaleTimeString('es-ES', { 
                hour: '2-digit', 
                minute: '2-digit', 
                second: '2-digit',
                hour12: false 
            });
            const formatted = `${day} ${month}, ${time}`;
            return h('div', { class: 'text-left' }, formatted);
        },
    },
]