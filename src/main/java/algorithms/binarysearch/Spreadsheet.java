package algorithms.binarysearch;

import java.util.HashMap;
import java.util.Map;

/**
 * 3484. Design Spreadsheet
 */
public class Spreadsheet {

    private Map<Integer, Integer>[] sheet;

    public Spreadsheet(int rows) {
        this.sheet = new Map[26];
        for (int i = 0; i < 26; i++) {
            sheet[i] = new HashMap<>();
        }
    }

    public void setCell(String cell, int value) {
        char column = cell.charAt(0);
        int row = Integer.parseInt(cell.substring(1));
        var allColumn = sheet[column - 'A'];
        allColumn.put(row, value);
    }

    private int getCell(String cell) {
        char column = cell.charAt(0);
        int row = Integer.parseInt(cell.substring(1));
        var allColumn = sheet[column - 'A'];
        return allColumn.getOrDefault(row,0);
    }

    public void resetCell(String cell) {
        char column = cell.charAt(0);
        int row = Integer.parseInt(cell.substring(1));
        var allColumn = sheet[column - 'A'];
        allColumn.remove(row);
    }

    public int getValue(String formula) {
        var parts = formula.substring(1).split("\\+");
        int left = tryParse(parts[0]);
        int right = tryParse(parts[1]);
        if (left == -1){
            left = getCell(parts[0]);
        }
        if (right == -1){
            right = getCell(parts[1]);
        }
        return left + right;
    }

    private int tryParse(String s) {
        try {
            return Integer.parseInt(s);
        } catch (Exception e) {
            return -1;
        }
    }
}
