import axios from "axios";
import type { APIResponse, Stock } from "./types";

const client = axios.create({
    baseURL: import.meta.env.VITE_API_URL,
    headers: {
        "Content-Type": "application/json",
    }
})

export default {
    async getStocks(page?: string) {
        const response = await client.get<APIResponse<Stock>>("/api/stocks", { params: { page } })
        return response.data
    }
}