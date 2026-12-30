ackage algorithms;

import java.util.*;

/**
 * 1882. Process Tasks Using Servers
 */
public class ProcessTasksUsingServers {

    public class Server {
        int freeTime = 0;
        int weight = 0;
        int index = 0;
        Server(int freeTime, int weight, int index) {
            this.index = index;
            this.freeTime = freeTime;
            this.weight = weight;
        }
    }

    public int[] assignTasks(int[] servers, int[] tasks) {
        PriorityQueue<Server> runningServers = new PriorityQueue<>((a,b) -> {
            if (a.freeTime != b.freeTime) return a.freeTime - b.freeTime;
            if (a.weight != b.weight) return a.weight - b.weight;
            return a.index - b.index;
        });
        PriorityQueue<Server> freeServers = new PriorityQueue<>((a,b) -> {
            if (a.weight != b.weight) return a.weight - b.weight;
            return a.index - b.index;
        });

        for (int i = 0; i < servers.length; i++) {
            Server server = new Server(0, servers[i], i);
            freeServers.add(server);
        }

        int[] result = new int[tasks.length];
        int index = 0;
        int time = 0;
        while(index < tasks.length) {
            while (!runningServers.isEmpty() && runningServers.peek().freeTime <= time) {
                freeServers.offer(runningServers.poll());
            }
            if (freeServers.isEmpty()) {
                Server nextServer = runningServers.peek();
                time = nextServer.freeTime;
                continue;
            }
            while (index <= time && !freeServers.isEmpty() && index < tasks.length) {
                Server server = freeServers.poll();
                result[index] = server.index;
                server.freeTime = time + tasks[index];
                runningServers.offer(server);
                index++;
            }
            time++;
        }
        return result;
    }

}
