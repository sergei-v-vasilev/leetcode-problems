package algorithms;

import java.util.Arrays;
import java.util.Comparator;

/**
 * 2747. Count Zero Request Servers
 */
public class CountZeroRequestServers {

    public int[] countServers(int n, int[][] logs, int x, int[] queries) {
        Integer[] order = new Integer[queries.length];
        for (int i = 0; i < order.length; i++) {
            order[i] = i;
        }
        Arrays.sort(order, Comparator.comparingInt(i -> queries[i]));
        Arrays.sort(logs, Comparator.comparingInt(a -> a[1]));

        int[] servers = new int[n];
        int[] results = new int[queries.length];
        int activeServers = 0;
        int startWindow = 0;
        int endWindow = 0;


        for (int i : order) {
            int query = queries[i];
            while (endWindow < logs.length && logs[endWindow][1] <= query) {
                int serverId = logs[endWindow][0] - 1;
                servers[serverId]++;
                if (servers[serverId] == 1) {
                    activeServers++;
                }
                endWindow++;
            }
            while (startWindow < endWindow && logs[startWindow][1] < query - x) {
                int serverId = logs[startWindow][0] - 1;
                servers[serverId]--;
                if (servers[serverId] == 0) {
                    activeServers--;
                }
                startWindow++;
            }
            results[i] = n - activeServers;
        }
        return results;
    }
}
