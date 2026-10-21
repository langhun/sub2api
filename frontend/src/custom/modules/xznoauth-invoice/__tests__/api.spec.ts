import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiClient = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))

vi.mock('@/api/client', () => ({ apiClient }))

import { invoiceAPI } from '../api'

describe('XZNOAuth invoice facade API contract', () => {
  beforeEach(() => vi.clearAllMocks())

  it('filters invoice orders through the server-side merchant check', async () => {
    apiClient.post.mockResolvedValue({ data: { orderNos: ['ORDER-2'] } })

    await invoiceAPI.listEligibleOrderNos(['ORDER-1', 'ORDER-2'])

    expect(apiClient.post).toHaveBeenCalledWith('/custom/invoices/eligible-orders', {
      orderNos: ['ORDER-1', 'ORDER-2'],
    })
  })

  it('splits large eligibility scans into bounded requests', async () => {
    const orderNos = Array.from({ length: 2001 }, (_, index) => `ORDER-${index}`)
    apiClient.post
      .mockResolvedValueOnce({ data: { orderNos: orderNos.slice(0, 1) } })
      .mockResolvedValueOnce({ data: { orderNos: orderNos.slice(1000, 1001) } })
      .mockResolvedValueOnce({ data: { orderNos: orderNos.slice(2000, 2001) } })

    const result = await invoiceAPI.listEligibleOrderNos(orderNos)

    expect(apiClient.post).toHaveBeenCalledTimes(3)
    expect(apiClient.post.mock.calls[0][1].orderNos).toHaveLength(1000)
    expect(apiClient.post.mock.calls[1][1].orderNos).toHaveLength(1000)
    expect(apiClient.post.mock.calls[2][1].orderNos).toHaveLength(1)
    expect(result.data.orderNos).toEqual(['ORDER-0', 'ORDER-1000', 'ORDER-2000'])
  })

  it('validates without creating tax payment orders', async () => {
    apiClient.post.mockResolvedValue({ data: {} })

    await invoiceAPI.validateOrders({ orderNos: ['ORDER-1'], needPayTax: true })

    expect(apiClient.post).toHaveBeenCalledWith('/custom/invoices/validate', {
      orderNos: ['ORDER-1'],
      needPayTax: true,
      createTaxPayments: false,
    })
  })

  it('sends only the selected tax order number for payment status', async () => {
    apiClient.post.mockResolvedValue({ data: { paid: false } })

    await invoiceAPI.checkTaxPayment({ taxOrderNo: 'INV-TAX-1' })

    expect(apiClient.post).toHaveBeenCalledWith('/custom/invoices/tax-payments/status', { taxOrderNo: 'INV-TAX-1' })
  })

  it('requests and cancels a saved application without a request body', async () => {
    apiClient.post.mockResolvedValue({ data: {} })

    await invoiceAPI.getTaxPayments(42)
    await invoiceAPI.cancelInvoice(42)

    expect(apiClient.post).toHaveBeenNthCalledWith(1, '/custom/invoices/42/tax-payments')
    expect(apiClient.post).toHaveBeenNthCalledWith(2, '/custom/invoices/42/cancel')
  })

  it('uses the local facade page_size parameter', async () => {
    apiClient.get.mockResolvedValue({ data: {} })

    await invoiceAPI.listInvoices({ page: 2, pageSize: 50 })

    expect(apiClient.get).toHaveBeenCalledWith('/custom/invoices', { params: { page: 2, page_size: 50 } })
  })

  it('downloads completed invoices as binary data', async () => {
    apiClient.get.mockResolvedValue({ data: new Blob(['%PDF-1.7']) })

    await invoiceAPI.downloadInvoicePDF(42)

    expect(apiClient.get).toHaveBeenCalledWith('/custom/invoices/42/pdf', { responseType: 'blob' })
  })
})
