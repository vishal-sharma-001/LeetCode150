package main
import "fmt"

func removeDuplicatesTest(){
	arr:= []int{1, 1, 3, 3, 5}
	removeDuplicates(arr)
	fmt.Println(arr)
}

func removeDuplicates(nums []int) int {
    i,j:=1,1
    for(j<len(nums)){
        for(j<len(nums) && nums[j] == nums[j-1]){
            j++
        }
        
        if(j < len(nums)){
            nums[i]=nums[j]
            i++
            j++

        }
    }
    return i
}