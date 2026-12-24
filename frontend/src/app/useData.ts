import { useEffect, useState } from 'react';

export function useData<T>(load: () => Promise<T>) {
  const [state, setState] = useState<{ data: T | null; failed: boolean }>({
    data: null, failed: false,
  });

  useEffect(() => {
    let active = true;
    load().then(
      (data) => { if (active) setState({ data, failed: false }); },
      () => { if (active) setState({ data: null, failed: true }); },
    );
    return () => { active = false; };
  }, [load]);

  return state;
}
