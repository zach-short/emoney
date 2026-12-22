import {
  useCallback,
  useEffect,
  useEffectEvent,
  useRef,
  useState,
} from "react";
import { ApiResponse } from "@/lib/utils/api.service";

const REFETCH_RETRY_DELAYS_MS = [1000, 2000, 4000] as const;

const REQUEST_TIMEOUT_MS = 10_000;

interface FetchRun {
  disposed: boolean;
  inFlight: boolean;
  dirty: boolean;
  succeeded: boolean;
  failing: boolean;
  retriesUsed: number;
  retryTimer: ReturnType<typeof setTimeout> | null;
  requestTimer: ReturnType<typeof setTimeout> | null;
  trigger: () => void;
}

export function usePublicFetch<T, P = any>(
  resourceFn: (...args: P[]) => Promise<ApiResponse<T>>,
  options: {
    resourceParams?: P[];
    dependencies?: any[];
    enabled?: boolean;
    onRefetchError?: () => void;
  } = {},
) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<any>(null);
  const [loading, setLoading] = useState<boolean>(true);

  const {
    resourceParams = [],
    dependencies = [],
    enabled = true,
    onRefetchError,
  } = options;

  const requestSeqRef = useRef(0);
  const appliedSeqRef = useRef(0);
  const runRef = useRef<FetchRun | null>(null);

  const notifyRefetchError = useEffectEvent(() => {
    onRefetchError?.();
  });

  const getRequest = useEffectEvent(() => ({
    fn: resourceFn,
    params: resourceParams,
  }));

  const dependencyKey = JSON.stringify(dependencies);

  useEffect(() => {
    if (!enabled) return;

    const run: FetchRun = {
      disposed: false,
      inFlight: false,
      dirty: false,
      succeeded: false,
      failing: false,
      retriesUsed: 0,
      retryTimer: null,
      requestTimer: null,
      trigger: () => {},
    };

    const request = async () => {
      run.inFlight = true;
      const seq = ++requestSeqRef.current;
      setLoading(true);

      const { fn, params } = getRequest();

      const timedOut = new Promise<ApiResponse<T>>((resolve) => {
        run.requestTimer = setTimeout(() => {
          run.requestTimer = null;
          resolve({ success: false, error: { status: 408, timedOut: true } });
        }, REQUEST_TIMEOUT_MS);
      });

      let response: ApiResponse<T>;
      try {
        response = await Promise.race([fn(...params), timedOut]);
      } catch (error) {
        response = { success: false, error };
      }

      if (run.requestTimer !== null) {
        clearTimeout(run.requestTimer);
        run.requestTimer = null;
      }

      if (run.disposed) return;

      run.inFlight = false;

      if (seq > appliedSeqRef.current) {
        if (response.success) {
          appliedSeqRef.current = seq;
          run.succeeded = true;
          run.failing = false;
          run.retriesUsed = 0;
          setData(response.data ?? null);
          setError(null);
        } else if (!run.succeeded) {
          appliedSeqRef.current = seq;
          setData(null);
          setError(response.error);
        } else {
          if (!run.failing) {
            run.failing = true;
            notifyRefetchError();
          }

          if (
            !run.dirty &&
            run.retriesUsed < REFETCH_RETRY_DELAYS_MS.length
          ) {
            const delay = REFETCH_RETRY_DELAYS_MS[run.retriesUsed];
            run.retriesUsed += 1;
            run.retryTimer = setTimeout(() => {
              run.retryTimer = null;
              request();
            }, delay);
          }
        }
      }

      if (run.dirty) {
        run.dirty = false;
        request();
      } else if (run.retryTimer === null) {
        setLoading(false);
      }
    };

    run.trigger = () => {
      if (run.retryTimer !== null) {
        clearTimeout(run.retryTimer);
        run.retryTimer = null;
      }
      run.retriesUsed = 0;

      if (run.inFlight) {
        run.dirty = true;
        return;
      }

      request();
    };

    runRef.current = run;
    request();

    return () => {
      run.disposed = true;
      if (run.retryTimer !== null) {
        clearTimeout(run.retryTimer);
        run.retryTimer = null;
      }
      if (run.requestTimer !== null) {
        clearTimeout(run.requestTimer);
        run.requestTimer = null;
      }
      if (runRef.current === run) {
        runRef.current = null;
      }
    };
  }, [enabled, dependencyKey]);

  const refetch = useCallback(() => {
    runRef.current?.trigger();
  }, []);

  return { data, error, loading: enabled ? loading : false, refetch };
}

interface PublicActionOptions<T = any> {
  onSuccess?: (data: T) => void | Promise<void>;
  onError?: (error: any) => void | Promise<void>;
  resetOnSuccess?: boolean;
}

export function usePublicAction<T, P extends any[]>(
  resourceFn: (...args: P) => Promise<ApiResponse<T>>,
  options: PublicActionOptions<T> = {},
) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<any>(null);
  const [data, setData] = useState<T | null>(null);
  const { onSuccess, onError, resetOnSuccess = true } = options;

  const execute = async (...params: P) => {
    setLoading(true);

    if (resetOnSuccess) {
      setError(null);
      setData(null);
    }

    try {
      const response = await resourceFn(...params);

      if (response.success) {
        setData(response.data ?? null);
        if (onSuccess && response.data !== undefined) {
          await onSuccess(response.data);
        }
        return response.data ?? null;
      } else {
        setError(response.error);
        if (onError) {
          onError(response.error);
        }
        return null;
      }
    } catch (error) {
      setError(error);
      if (onError) {
        onError(error);
      }
      return null;
    } finally {
      setLoading(false);
    }
  };

  return { execute, loading, error, data };
}
