export interface APIResponse<T> {
    items: T[]
    next_page: string
}

export interface Stock {
    ticker: string
    company: string
    target_price_from: number
    target_price_to: number
    action: string
    time: string
}