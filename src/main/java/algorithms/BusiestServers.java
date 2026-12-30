package algorithms;

import java.util.*;

/**
 * 1606. Find Servers That Handled Most Number of Requests
 *
 */
public class BusiestServers {

    private class BusyServer {
        int freeTime;
        int index;
        int processedTasks;

        public BusyServer(int freeTime, int index, int processedTasks) {
            this.freeTime = freeTime;
            this.index = index;
            this.processedTasks = processedTasks;
        }
    }

    private class Task {
        int index;
        int arrivalTime;
        int loadTime;

        public Task(int arrivalTime, int loadTime, int index) {
            this.arrivalTime = arrivalTime;
            this.loadTime = loadTime;
            this.index = index;
        }
    }


    public List<Integer> busiestServers(int k, int[] arrival, int[] load) {
        Task[] tasks = new Task[arrival.length];
        for (int i = 0; i < arrival.length; i++) {
            tasks[i] = new Task(arrival[i], load[i], i);
        }
        Arrays.sort(tasks, (a, b) -> {
            if (a.arrivalTime == b.arrivalTime) {
                return a.index - b.index;
            } else {
                return a.arrivalTime - b.arrivalTime;
            }
        });

        PriorityQueue<BusyServer> busyServersQueue = new PriorityQueue<>(Comparator.comparingInt(a -> a.freeTime));
        // server index -> processed tasks
        TreeMap<Integer, Integer> freeServers = new TreeMap<>();
        for (int i = 0; i < k; i++) {
            freeServers.put(i, 0);
        }

        int time = 0;
        int i = 0;
        while (i < tasks.length) {
            var task = tasks[i];
            while (!busyServersQueue.isEmpty() && busyServersQueue.peek().freeTime <= task.arrivalTime) {
                var server = busyServersQueue.poll();
                freeServers.put(server.index, server.processedTasks);
            }
            if (!freeServers.isEmpty()) {
                var nextServer = freeServers.ceilingKey(task.index % k);
                if (nextServer == null) {
                    nextServer = freeServers.firstKey();
                }
                var busyServer = new BusyServer(
                        task.arrivalTime + task.loadTime, nextServer, freeServers.get(nextServer) + 1
                );
                busyServersQueue.add(busyServer);
                freeServers.remove(nextServer);

            }
            i++;
        }
        while (!busyServersQueue.isEmpty()) {
            var server = busyServersQueue.poll();
            freeServers.put(server.index, server.processedTasks);
        }

        int maxProcessedTasks = 0;
        // processed tasks -> serverIds
        Map<Integer, List<Integer>> busisiestMap = new HashMap<>();
        for  (Map.Entry<Integer, Integer> entry : freeServers.entrySet()) {
            var serverIndex = entry.getKey();
            var processedTasks = entry.getValue();
            var list = busisiestMap.getOrDefault(processedTasks, new ArrayList<>());
            list.add(serverIndex);
            busisiestMap.put(processedTasks, list);
            if (maxProcessedTasks < processedTasks) {
                maxProcessedTasks = processedTasks;
            }
        }
        return busisiestMap.get(maxProcessedTasks);
    }
}
