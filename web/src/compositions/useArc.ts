import useApiClient from '~/compositions/useApiClient';
import { arcApi } from '~/lib/arc';

const api = arcApi(useApiClient());

export const useArc = () => api;
