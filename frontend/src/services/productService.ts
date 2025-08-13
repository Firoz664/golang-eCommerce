import api from './api';
import type {
  Product,
  CreateProductRequest,
  UpdateProductRequest,
  ProductsResponse,
  ProductFilters,
} from '../types';

export const productService = {
  async getProducts(filters?: ProductFilters): Promise<ProductsResponse> {
    const params = new URLSearchParams();
    
    if (filters) {
      Object.entries(filters).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          params.append(key, String(value));
        }
      });
    }

    const response = await api.get(`/products?${params.toString()}`);
    return response.data.data;
  },

  async getProduct(id: string): Promise<Product> {
    const response = await api.get(`/products/${id}`);
    return response.data.data;
  },

  async createProduct(data: CreateProductRequest): Promise<Product> {
    const response = await api.post('/products', data);
    return response.data.data;
  },

  async updateProduct(id: string, data: UpdateProductRequest): Promise<Product> {
    const response = await api.put(`/products/${id}`, data);
    return response.data.data;
  },

  async deleteProduct(id: string): Promise<void> {
    await api.delete(`/products/${id}`);
  },

  async getCategories(): Promise<string[]> {
    const response = await api.get('/products/categories');
    return response.data.data;
  },
};