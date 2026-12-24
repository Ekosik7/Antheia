import { useCallback, useEffect, useState } from 'react';

export function useData<T>(load: () => Promise<T>, sourceVersion = 0) {
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<{ data: T | null; failed: boolean; attempt: number; sourceVersion: number }>({
    data: null, failed: false, attempt: 0, sourceVersion,
  });
  const reload = useCallback(() => setAttempt((value) => value + 1), []);

  useEffect(() => {
    let active = true;
    load().then(
      (data) => { if (active) setState({ data, failed: false, attempt, sourceVersion }); },
      () => { if (active) setState({ data: null, failed: true, attempt, sourceVersion }); },
    );
    return () => { active = false; };
  }, [load, attempt, sourceVersion]);

  const current = state.attempt === attempt && state.sourceVersion === sourceVersion;
  return { data: current ? state.data : null, failed: current && state.failed, reload };
}
