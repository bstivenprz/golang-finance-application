<script setup lang="ts">
import api from '@/api';
import DataTable from './data-table.vue';
import { columns } from '@/lib/columns';
import type { Stock } from '@/api/types';
import { ref, watch } from 'vue';
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert';
import { BugIcon, Loader2Icon } from 'lucide-vue-next';

const scope = ref<string | undefined>()
const stocks = ref<Stock[]>([])
const nextPage = ref<string | undefined>()
const loading = ref(false)
const error = ref<Error | null>(null)

const fetchStocks = async () => {
    try {
        loading.value = true
        error.value = null
        const response = await api.getStocks(scope.value)
        stocks.value = [...stocks.value, ...response.items]
        nextPage.value = response.next_page
    } catch (err) {
        error.value = err as Error
    } finally {
        loading.value = false
    }
}

const handleNextPage = () => {
    if (nextPage.value) {
        scope.value = nextPage.value
    }
}

// Initial fetch
fetchStocks()

// Watch for scope changes to fetch next page
watch(scope, () => {
    if (scope.value) {
        fetchStocks()
    }
})
</script>

<template>
    <div v-if="loading && stocks.length === 0" class="flex justify-center items-center h-full py-8">
        <Loader2Icon class="w-4 h-4 animate-spin" />
    </div>

    <Alert v-else-if="error && stocks.length === 0" variant="destructive">
        <BugIcon />
        <AlertTitle>Error</AlertTitle>
        <AlertDescription>
            {{ error?.message }}
        </AlertDescription>
    </Alert>

    <div v-else>
        <DataTable 
            :columns="columns" 
            :data="stocks" 
            :next_page="nextPage"
            @next-page="handleNextPage"
        />
        <div v-if="loading" class="flex justify-center items-center py-2">
            <Loader2Icon class="w-4 h-4 animate-spin" />
        </div>
    </div>
</template>