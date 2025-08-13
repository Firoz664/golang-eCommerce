import { useQuery, useMutation, useQueryClient } from 'react-query';
import { productService } from '../services';
import type { ProductFilters, UpdateProductRequest } from '../types';
import toast from 'react-hot-toast';

export const useProducts = (filters?: ProductFilters) => {
  const queryClient = useQueryClient();
  
  const productsQuery = useQuery(
    ['products', filters],
    () => productService.getProducts(filters),
    {
      refetchOnWindowFocus: false,
      keepPreviousData: true,
    }
  );

  const createMutation = useMutation(productService.createProduct, {
    onSuccess: () => {
      queryClient.invalidateQueries('products');
      toast.success('Product created successfully');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'Failed to create product');
    },
  });

  const updateMutation = useMutation(
    ({ id, data }: { id: string; data: UpdateProductRequest }) =>
      productService.updateProduct(id, data),
    {
      onSuccess: () => {
        queryClient.invalidateQueries('products');
        toast.success('Product updated successfully');
      },
      onError: (error: any) => {
        toast.error(error.response?.data?.message || 'Failed to update product');
      },
    }
  );

  const deleteMutation = useMutation(productService.deleteProduct, {
    onSuccess: () => {
      queryClient.invalidateQueries('products');
      toast.success('Product deleted successfully');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'Failed to delete product');
    },
  });

  return {
    products: productsQuery.data?.products || [],
    total: productsQuery.data?.total || 0,
    totalPages: productsQuery.data?.total_pages || 0,
    currentPage: productsQuery.data?.page || 1,
    isLoading: productsQuery.isLoading,
    error: productsQuery.error,
    createProduct: createMutation.mutate,
    updateProduct: updateMutation.mutate,
    deleteProduct: deleteMutation.mutate,
    isCreating: createMutation.isLoading,
    isUpdating: updateMutation.isLoading,
    isDeleting: deleteMutation.isLoading,
  };
};

export const useProduct = (id: string) => {
  return useQuery(
    ['product', id],
    () => productService.getProduct(id),
    {
      enabled: !!id,
      refetchOnWindowFocus: false,
    }
  );
};

export const useCategories = () => {
  return useQuery('categories', productService.getCategories, {
    refetchOnWindowFocus: false,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
};