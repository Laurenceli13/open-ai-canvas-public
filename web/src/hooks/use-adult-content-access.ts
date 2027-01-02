import { useCallback, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";

import { confirmAdultContent, disableAdultContent, getAdultContentStatus, type AdultContentStatus } from "@/services/api/adult-content";
import { useUserStore } from "@/stores/use-user-store";

const adultContentQueryKey = (userId?: string) => ["adult-content-access", userId] as const;

export function useAdultContentAccess(enabled = true) {
    const queryClient = useQueryClient();
    const userId = useUserStore((state) => state.user?.id);
    const [updating, setUpdating] = useState(false);
    const query = useQuery({
        queryKey: adultContentQueryKey(userId),
        queryFn: ({ signal }) => getAdultContentStatus(signal),
        enabled: enabled && Boolean(userId),
        retry: false,
        staleTime: 30_000,
    });

    const update = useCallback(
        async (operation: () => Promise<AdultContentStatus>) => {
            setUpdating(true);
            try {
                const status = await operation();
                queryClient.setQueryData(adultContentQueryKey(userId), status);
                return status;
            } finally {
                setUpdating(false);
            }
        },
        [queryClient, userId],
    );

    const confirm = useCallback(() => update(confirmAdultContent), [update]);
    const disable = useCallback(() => update(disableAdultContent), [update]);

    return {
        unlocked: Boolean(query.data?.enabled),
        loading: query.isLoading || updating,
        updating,
        confirm,
        disable,
    };
}
