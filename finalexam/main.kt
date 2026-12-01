data class Student(val name: String, val percentage: Double)

fun main() {
    val students = listOf(
        Student("Asha", 82.5),
        Student("Ravi", 35.0),
        Student("Meena", 67.0),
        Student("John", 48.5)
    )

    // (a) Names of students who passed (percentage >= 40) using filter and map
    val passedNames = students
        .filter { it.percentage >= 40.0 }
        .map { it.name }
    println("Passed students: $passedNames")

    // (b) Names sorted by percentage in descending order
    val namesSortedByPercentageDesc = students
        .sortedByDescending { it.percentage }
        .map { it.name }
    println("Names sorted by percentage (desc): $namesSortedByPercentageDesc")

    // (c) Average percentage using map and average()
    val avgPercentage = students
        .map { it.percentage }
        .average()
    println("Average percentage: $avgPercentage")

    // (d) groupBy into "Pass" and "Fail" and print count in each group
    val groupedCounts = students
        .groupBy { if (it.percentage >= 40.0) "Pass" else "Fail" }
        .mapValues { (_, group) -> group.size }
    println("Counts by group: $groupedCounts")
}