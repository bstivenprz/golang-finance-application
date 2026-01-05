<script setup lang="ts" generic="TData, TValue">
import type { ColumnDef } from '@tanstack/vue-table'
import {
    FlexRender,
    getCoreRowModel,
    useVueTable,
} from '@tanstack/vue-table'

import {
    Table,
    TableBody,
    TableCell,
    TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'

const props = defineProps<{
    columns: ColumnDef<TData, TValue>[]
    data: TData[]
    next_page?: string
}>()

const emit = defineEmits<{
    nextPage: []
}>()

const table = useVueTable({
    get data() { return props.data },
    get columns() { return props.columns },
    getCoreRowModel: getCoreRowModel(),
})
</script>

<template>
    <div class="flex flex-col gap-2">
        <div class="border rounded-md">
            <Table>
                <TableBody>
                    <template v-if="table.getRowModel().rows?.length">
                        <TableRow v-for="row in table.getRowModel().rows" :key="row.id"
                            :data-state="row.getIsSelected() ? 'selected' : undefined">
                            <TableCell v-for="cell in row.getVisibleCells()" :key="cell.id">
                                <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
                            </TableCell>
                        </TableRow>
                    </template>
                    <template v-else>
                        <TableRow>
                            <TableCell :colspan="columns.length" class="h-24 text-center">
                                No results.
                            </TableCell>
                        </TableRow>
                    </template>
                </TableBody>
            </Table>
        </div>
    
        <div class="flex items-center justify-end space-x-2 py-2">
            <div class="flex-1 text-sm text-muted-foreground">
                {{ table.getRowModel().rows.length }} rows
            </div>
    
            <div class="space-x-2">
                <Button variant="outline" size="sm" :disabled="!next_page" @click="emit('nextPage')">Next</Button>
            </div>
        </div>
    </div>
</template>