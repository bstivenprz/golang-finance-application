<script setup lang="ts">
import AppBar from '@/components/app-bar.vue';
import { InfoIcon } from 'lucide-vue-next';
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert';
import Stocks from './components/stocks.vue';
</script>

<template>
  <div
    class="@container/main min-h-screen flex flex-1 flex-col bg-background antialiased font-sans selection:bg-primary selection:text-primary-foreground">
    <AppBar>Finnace Application</AppBar>

    <div class="container mx-auto px-4 flex flex-col gap-6 my-6">
      <Alert>
        <InfoIcon />
        <AlertTitle>Hello there!</AlertTitle>
        <AlertDescription>
          This is a finance application built with Vue and Go using stock data from external API.
        </AlertDescription>
      </Alert>

      <div>
        <h2 class="text-2xl font-semibold">Stocks</h2>
        <p class="text-sm text-muted-foreground">
          This is a list of stocks that are available in the database.
        </p>
      </div>

      <Stocks />
    </div>
  </div>
</template>