package algorithms.binarysearch;

import java.util.TreeMap;

/**
 * 732. My Calendar III
 */
public class MyCalendarThree {

    private TreeMap<Integer, Integer> intervals;
    private int maxK = 0;

    public MyCalendarThree() {
        this.intervals = new TreeMap<>();
    }

    public int book(int startTime, int endTime) {
        var tailMap = intervals.tailMap(startTime);
        for (var entry : tailMap.entrySet()) {
            var time = entry.getKey();
            if (endTime <= time) {
                break;
            }
            var counter = entry.getValue();
            if (counter + 1 > maxK) {
                maxK = counter + 1;
            }
            tailMap.put(time, counter + 1);
        }
        addToIntervals(startTime, 1);
        addToIntervals(endTime, -1);
        return maxK;
    }

    private void addToIntervals(int time, int increment) {
        if (!intervals.containsKey(time)) {
            var headMap = intervals.headMap(time);
            var counter = 1;
            if (!headMap.isEmpty()) { //for endTime cannot be empty
                counter = headMap.get(headMap.lastKey()) + increment;
            }
            intervals.put(time, counter);
            if (counter > maxK) {
                maxK = counter;
            }
        }
    }
}
